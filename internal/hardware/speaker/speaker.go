package speaker

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ygelfand/libcountertop/pkg/audio/aec"
	"github.com/ygelfand/libcountertop/pkg/audio/alsa"
	"github.com/ygelfand/libcountertop/pkg/audio/mix"
	"github.com/ygelfand/libcountertop/pkg/audio/tone"
	"github.com/ygelfand/libcountertop/pkg/audio/upsample"
	"github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/hook"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/safe"
	"github.com/ygelfand/libcountertop/pkg/runtime/service"

	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/lib/asp"
)

// The playback codec accepts one format only: 48 kHz, S16_LE, stereo.
const (
	Rate     = 48000
	Channels = 2
	Bits     = 16

	period  = 1024
	periods = 4

	full = 32768

	// Measured from the vendor HAL doing the same on a route change.
	codecSettle = 1100 * time.Millisecond
)

const VoiceRate = upsample.VoiceRate

const (
	Card = 0

	AmpSwitch = "Ext_Speaker_Amp_Switch"
)

type Player struct {
	startup atomic.Pointer[sharedcomponent.Progress]
	devMu   sync.Mutex
	pb      *alsa.Playback
	mixer   *alsa.Mixer

	OnOutput hook.Hook[Output]

	step atomic.Int32

	pathMu        sync.Mutex
	routing       route
	speakerMode   config.OutputMode
	headphoneMode config.OutputMode
	seq           sequences
	gain          int32
	ampOn         bool

	idle ampIdle

	voiceMu    sync.Mutex
	voice      upsample.Resampler
	resampling upsample.Kind

	stereo  bool
	tuning  *asp.Tuning
	drivers int
	tuned   map[config.Stream]*tunedStream
	on      atomic.Bool
	stale   atomic.Bool

	engine   *mix.Engine
	buf      []byte
	buffered atomic.Int64

	room    *aec.Ring
	roomed  atomic.Bool
	mono    []int16
	from    uint64
	anchor  sync.Mutex
	playing uint64
	at      time.Time

	underruns atomic.Uint64

	deaf atomic.Uint64

	sum []float32
}

func (p *Player) Engine() *mix.Engine { return p.engine }

func (p *Player) Attach(s mix.Source) { p.engine.Attach(s) }

func (p *Player) SetTap(t mix.Tap) { p.engine.SetTap(t) }

func (p *Player) Written() uint64 { return p.engine.Written() }

func (p *Player) Latency() time.Duration { return p.engine.Latency() }

func (p *Player) DuckMedia(on bool) { p.engine.DuckMedia(on) }

func (p *Player) SetActive(on bool) { p.engine.SetActive(on) }

func New() *Player {
	saved := config.Get().Speaker
	p := &Player{
		speakerMode:   saved.SpeakerOutput,
		headphoneMode: saved.HeadphoneOutput,
		gain:          int32(saved.SpeakerGain),
		stereo:        component.Board().Stereo,
		room:          aec.NewRing(Rate),
	}
	p.routing = routeFor(pluggedIn(), p.speakerMode, p.headphoneMode)
	p.engine = mix.NewEngine(mix.Format{Rate: Rate, Channels: Channels, Period: period}, p)
	p.engine.DuckDB = func() float64 { return config.Get().Media.DuckDB }
	p.voice, p.resampling = upsample.New(upsample.Sinc, Rate)
	p.SetVolume(VolumeSteps)
	p.on.Store(config.DefaultASP)

	files := component.Board().Tuning
	if !files.Listed() {
		return p
	}
	t, err := asp.Load(asp.VendorDir, files)
	if err != nil {
		slog.Error("the driver tuning is not available, playing untuned", "err", err)
		return p
	}
	if _, err := t.Chain(period); err != nil {
		slog.Error("the driver tuning will not run, playing untuned", "err", err)
		return p
	}
	p.tuning = t
	p.drivers = 1
	if p.stereo {
		p.drivers = Channels
	}
	p.tuned = map[config.Stream]*tunedStream{}
	return p
}

type tunedStream struct {
	chains []*asp.Chain
	lanes  [][]float32
	volume float64
	fed    bool
	ran    bool
}

func (p *Player) tunedFor(s config.Stream) (*tunedStream, error) {
	if t, ok := p.tuned[s]; ok {
		return t, nil
	}
	t := &tunedStream{}
	for range p.drivers {
		c, err := p.tuning.Chain(period)
		if err != nil {
			return nil, err
		}
		t.chains = append(t.chains, c)
		t.lanes = append(t.lanes, make([]float32, period))
	}
	p.tuned[s] = t
	return t, nil
}

var (
	once   sync.Once
	shared *Player
)

func init() {
	// The amplifier hisses when nothing drives the DAC, and toggling it pops.
	component.Register(sharedcomponent.Hardware, Get, sharedcomponent.Order(6),
		sharedcomponent.Supervise(service.Restart(time.Second, 30*time.Second)))
}

func Get() *Player {
	once.Do(func() { shared = New() })
	return shared
}

func (p *Player) Name() string { return "speaker" }

// The first mixer write enumerates the card, which takes over a second.
func (p *Player) open() error {
	m, err := alsa.OpenMixer(Card)
	if err != nil {
		return fmt.Errorf("speaker: opening mixer: %w", err)
	}

	p.prepare(m)
	pb, err := alsa.OpenPlayback(Card, PlaybackDevice, alsa.Config{
		Channels:   Channels,
		Rate:       Rate,
		Format:     alsa.FormatS16LE,
		Bits:       Bits,
		PeriodSize: period,
		Periods:    periods,
	})
	if err != nil {
		_ = m.Close()
		return fmt.Errorf("speaker: opening playback: %w", err)
	}

	p.devMu.Lock()
	p.pb, p.mixer = pb, m
	p.devMu.Unlock()
	return nil
}

func (p *Player) device() (*alsa.Playback, *alsa.Mixer) {
	p.devMu.Lock()
	defer p.devMu.Unlock()
	return p.pb, p.mixer
}

func (p *Player) route() {
	p.pathMu.Lock()
	defer p.pathMu.Unlock()
	p.apply(p.path(p.routing.out))
}

func (p *Player) path(out Output) []kctl {
	seq := p.seq.path[out]
	if out != OutputSpeaker || p.seq.gain == "" {
		return seq
	}
	return append(slices.Clone(seq), kctl{name: p.seq.gain, level: p.gain})
}

func (p *Player) SetGain(level int) {
	p.pathMu.Lock()
	defer p.pathMu.Unlock()
	p.gain = int32(level)
	if p.seq.gain != "" && p.routing.out == OutputSpeaker {
		p.apply([]kctl{{name: p.seq.gain, level: p.gain}})
	}
}

func (p *Player) amp(on bool) {
	p.pathMu.Lock()
	defer p.pathMu.Unlock()

	p.ampOn = on
	if !p.routing.speaker {
		return
	}
	if on {
		p.apply(p.seq.on)
		return
	}
	p.apply(p.seq.off)
}

func (p *Player) Output() Output {
	p.pathMu.Lock()
	defer p.pathMu.Unlock()
	return p.routing.out
}

func (p *Player) SetOutputs(speaker, headphone config.OutputMode) {
	p.pathMu.Lock()
	p.speakerMode, p.headphoneMode = speaker, headphone
	p.pathMu.Unlock()
	p.reroute(pluggedIn())
}

func (p *Player) reroute(plugged bool) {
	p.pathMu.Lock()
	was := p.routing
	want := routeFor(plugged, p.speakerMode, p.headphoneMode)
	if want == was {
		p.pathMu.Unlock()
		return
	}
	p.routing = want
	if was.speaker {
		p.apply(p.seq.off)
	}
	moved := want.out != was.out
	if moved {
		p.apply(p.seq.leave[was.out])
		p.apply(p.path(want.out))
	}
	p.pathMu.Unlock()

	if moved {
		time.Sleep(codecSettle)
	}
	p.amp(true)

	slog.Info("output changed", "output", want.out, "speaker", want.speaker)
	if moved {
		p.OnOutput.Emit(want.out)
	}
}

func (p *Player) watchJack(ctx context.Context) {
	t := time.NewTicker(jackPoll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.reroute(pluggedIn())
		}
	}
}

type controls interface {
	Find(name string) (alsa.Control, error)
	SetEnum(name, item string) error
	SetInt(name string, v uint32) error
	SetBytes(name string, data []byte) error
}

// prepare readies the mixer for opening playback, which comes before Run.
func (p *Player) prepare(m controls) {
	p.choose(m)
	write(m, p.sequences().before)
}

func (p *Player) choose(m controls) {
	seq := sequencesFor(func(c string) bool {
		_, err := m.Find(c)
		return err == nil
	})
	p.pathMu.Lock()
	p.seq = seq
	p.pathMu.Unlock()
}

func (p *Player) sequences() sequences {
	p.pathMu.Lock()
	defer p.pathMu.Unlock()
	return p.seq
}

func (p *Player) apply(seq []kctl) {
	_, mixer := p.device()
	if mixer == nil {
		return
	}
	write(mixer, seq)
}

func write(mixer controls, seq []kctl) {
	for _, c := range seq {
		var err error
		switch {
		case c.value != "":
			err = mixer.SetEnum(c.name, c.value)
		case c.blob != nil:
			err = mixer.SetBytes(c.name, c.blob)
		default:
			err = mixer.SetInt(c.name, uint32(c.level))
		}
		if err != nil {
			slog.Error("mixer write failed", "control", c.name, "err", err)
		}
	}
}

func (p *Player) Run(ctx context.Context) error {
	pb, _ := p.device()
	if pb == nil {
		return errors.New("speaker: the playback device is not held")
	}

	// The vendor HAL's route change order: route with the amplifier off, let the codec idle, enable the amplifier, feed.
	out := p.Output()
	p.apply(p.sequences().init)
	p.route()

	select {
	case <-ctx.Done():
		return nil
	case <-time.After(codecSettle):
	}

	p.amp(true)
	slog.Info("playback path up", "output", out)
	p.OnOutput.Emit(out)
	safe.Go("jack watcher", func() { p.watchJack(ctx) })

	return p.engine.Run(ctx)
}

func (p *Player) Write(ctx context.Context, out []int16) error {
	pb, _ := p.device()
	if pb == nil {
		return errors.New("speaker: the playback device is not held")
	}
	if cap(p.buf) < len(out)*2 {
		p.buf = make([]byte, len(out)*2)
	}
	buf := p.buf[:len(out)*2]
	for i, v := range out {
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(v))
	}
	if err := mix.Send(ctx, pb, buf, &p.underruns); err != nil {
		return err
	}
	queued, err := pb.Delay()
	if err != nil {
		return nil
	}
	queued = max(queued, 0)
	p.buffered.Store(int64(queued))
	p.anchor.Lock()
	p.playing, p.at = p.from+uint64(len(out)/Channels)-uint64(queued), time.Now()
	p.anchor.Unlock()
	return nil
}

func (p *Player) Playing() (frame uint64, at time.Time, ok bool) {
	p.anchor.Lock()
	defer p.anchor.Unlock()
	return p.playing, p.at, !p.at.IsZero()
}

func (p *Player) Room(from uint64, dst []int16) bool {
	return p.roomed.Load() && p.room.Read(from, dst)
}

func (p *Player) Delay() time.Duration {
	return time.Duration(p.buffered.Load()) * time.Second / Rate
}

func (p *Player) Played(out, room []int16, from uint64) {
	p.gate(p.engine.Feeding())
	if cap(p.mono) < len(out)/Channels {
		p.mono = make([]int16, len(out)/Channels)
	}
	p.mono = p.mono[:len(out)/Channels]
	clear(p.mono)
	if room != nil {
		for f := range p.mono {
			p.mono[f] = int16((int32(room[f*Channels]) + int32(room[f*Channels+1])) / Channels)
		}
	}
	p.room.Commit(from, p.mono)
	p.roomed.Store(room != nil)
	p.from = from
}

func (p *Player) gate(playing bool) {
	p.pathMu.Lock()
	want, on := p.seq.idleOff, p.ampOn
	p.pathMu.Unlock()
	if !want {
		return
	}

	switch p.idle.next(playing, on, time.Now()) {
	case ampOn:
		slog.Debug("speaker amplifier on, audio arrived")
		p.amp(true)
	case ampOff:
		slog.Debug("speaker amplifier off, idle", "after", idleAfter)
		p.amp(false)
	}
}

func (p *Player) Render(parts []mix.Part, dst []int16) {
	n := len(dst)
	out := p.Output()
	mono := out == OutputSpeaker && !p.stereo
	tuned := out == OutputSpeaker && p.tuning != nil && p.on.Load()
	main := float64(p.step.Load()) / VolumeSteps

	if cap(p.sum) < n {
		p.sum = make([]float32, n)
	}
	sum := p.sum[:n]
	clear(sum)

	for _, part := range parts {
		if part.Level == 0 {
			continue
		}
		volume := main * float64(part.Level)
		gain := gainFor(out, volume)
		if !tuned {
			addScaled(sum, part.Samples, gain, mono)
			continue
		}
		t, err := p.tunedFor(part.Stream)
		if err != nil {
			slog.Error(
				"the driver tuning will not run for a stream, playing it untuned",
				"stream",
				part.Stream,
				"err",
				err,
			)
			addScaled(sum, part.Samples, gain, mono)
			continue
		}
		t.feed(part.Samples, mono)
		t.volume = volume
	}

	if tuned {
		p.runChains(out, sum)
	}
	for i, v := range sum {
		dst[i] = mix.Clamp(int32(v))
	}
}

func (p *Player) runChains(out Output, sum []float32) {
	stale := p.stale.Swap(false)
	for _, t := range p.tuned {
		if stale {
			for _, c := range t.chains {
				c.Reset()
			}
		}
		if !t.fed && !t.ran {
			continue
		}
		gain := gainFor(out, t.volume) * full
		for c, chain := range t.chains {
			// The tuning's limiter holds a fixed ceiling.
			chain.Process(t.lanes[c], t.volume)
		}
		right := t.lanes[len(t.lanes)-1]
		for i, j := 0, 0; i < len(sum); i, j = i+Channels, j+1 {
			sum[i] += t.lanes[0][j] * gain
			sum[i+1] += right[j] * gain
		}
		for _, l := range t.lanes {
			clear(l)
		}
		t.ran, t.fed = t.fed, false
	}
}

func (t *tunedStream) feed(samples []int16, mono bool) {
	for i, j := 0, 0; i < len(samples); i, j = i+Channels, j+1 {
		l, r := frame(samples, i)
		l, r = l/full, r/full
		if mono {
			t.lanes[0][j] += (l + r) / 2
			continue
		}
		t.lanes[0][j] += l
		if len(t.lanes) > 1 {
			t.lanes[1][j] += r
		}
	}
	t.fed = true
}

func addScaled(sum []float32, samples []int16, gain float32, mono bool) {
	for i := 0; i < len(samples); i += Channels {
		l, r := frame(samples, i)
		l, r = l*gain, r*gain
		if mono {
			l = (l + r) / 2
			r = l
		}
		sum[i] += l
		sum[i+1] += r
	}
}

func frame(samples []int16, i int) (l, r float32) {
	l = float32(samples[i])
	if i+1 < len(samples) {
		r = float32(samples[i+1])
	}
	return l, r
}

func (p *Player) Play(samples []int16) { p.PlayStream(config.StreamMedia, samples) }

func (p *Player) PlayStream(s config.Stream, samples []int16) {
	if pb, _ := p.device(); pb == nil {
		if n := p.deaf.Add(1); n == 1 || n%100 == 0 {
			slog.Warn("audio dropped, no playback device", "times", n)
		}
		return
	}

	p.engine.Push(s, samples)
}

func (p *Player) Take() []int16 { return p.engine.Take(config.StreamMedia) }

func (p *Player) Lane(s config.Stream) mix.Lane { return p.engine.Lane(s) }

func (p *Player) Heard(s config.Stream, within time.Duration) bool {
	return p.engine.Bus.Heard(s, within)
}

func (p *Player) PlayVoice(mono []int16) {
	p.voiceMu.Lock()
	out := p.voice.Run(mono, make([]int16, 0, len(mono)*(Rate/VoiceRate)*Channels))
	p.voiceMu.Unlock()

	p.PlayStream(config.StreamVoice, out)
}

func (p *Player) Drain() {
	p.engine.Clear()

	p.voiceMu.Lock()
	p.voice.Reset()
	p.voiceMu.Unlock()
}

func (p *Player) SetResampling(r config.Resampling) config.Resampling {
	p.voiceMu.Lock()
	defer p.voiceMu.Unlock()

	p.voice, p.resampling = upsample.New(upsample.Kind(r), Rate)
	return config.Resampling(p.resampling)
}

func (p *Player) SetASP(on bool) bool {
	on = on && p.tuning != nil
	if on && !p.on.Load() {
		p.stale.Store(true)
	}
	p.on.Store(on)
	return on
}

func (p *Player) ASP() bool { return p.on.Load() }

func (p *Player) Resampling() config.Resampling {
	p.voiceMu.Lock()
	defer p.voiceMu.Unlock()
	return config.Resampling(p.resampling)
}

func (p *Player) Splices() uint64 { return p.engine.Splices() }

func (p *Player) Underruns() uint64 { return p.underruns.Load() }

func (p *Player) Clipped() uint64 {
	p.voiceMu.Lock()
	defer p.voiceMu.Unlock()
	return p.voice.Clipped()
}

func (p *Player) Queued() int { return p.engine.Len() / Channels }

func (p *Player) Beep(freq float64, ms int, level float64) {
	p.Chime(config.StreamFeedback, level, tone.Note{Freq: freq, Ms: ms})
}

func (p *Player) Chime(s config.Stream, level float64, notes ...tone.Note) {
	p.Overlay(s, mix.Chime(Rate, Channels, level, notes...))
}

func (p *Player) Overlay(s config.Stream, samples []int16) {
	if pb, _ := p.device(); pb == nil {
		p.PlayStream(s, samples)
		return
	}

	p.engine.Overlay(s, samples)
}

func (p *Player) SetLevel(s config.Stream, level int) {
	p.engine.SetGain(s, float32(volume.Clamp(level))/100)
}

func (p *Player) Mute(s config.Stream, on bool) { p.engine.Mute(s, on) }

func (p *Player) Muted(s config.Stream) bool { return p.engine.Muted(s) }

func (p *Player) SetVolume(step int) { p.step.Store(int32(max(0, min(step, VolumeSteps)))) }

func (p *Player) Step() int { return int(p.step.Load()) }

func (p *Player) MainGain() float32 { return volume.Gain(p.Step() * 100 / VolumeSteps) }

func (p *Player) Close() error {
	p.apply(p.sequences().close)

	p.devMu.Lock()
	pb, mixer := p.pb, p.mixer
	p.pb, p.mixer = nil, nil
	p.devMu.Unlock()

	if mixer != nil {
		_ = mixer.Close()
	}
	if pb == nil {
		return nil
	}
	return pb.Close()
}
