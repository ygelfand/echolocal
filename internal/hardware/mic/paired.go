//go:build board_athena || board_donut

package mic

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"syscall"

	"github.com/ygelfand/libcountertop/pkg/audio/alsa"
	"github.com/ygelfand/libcountertop/pkg/audio/resample"
)

// pcm is an open capture device, as alsa.Capture is.
type pcm interface {
	Read(buf []byte) (int, error)
	Delay() (int, error)
	Close() error
}

type paired struct {
	mics, ref    pcm
	micRS, refRS *resample.Rational

	micRaw, refRaw []byte
	micIn, refIn   []int16
	micOut, refOut []int16
}

func openCapture() (stream, error) {
	setupConverter()

	p := &paired{
		micRS:  resample.NewRational(micRate, Rate, micChannels),
		refRS:  resample.NewRational(refRate, Rate, refChannels),
		micRaw: make([]byte, micPeriod*micChannels*4),
		refRaw: make([]byte, refPeriod*refChannels*2),
		micIn:  make([]int16, micPeriod*micChannels),
		refIn:  make([]int16, refPeriod*refChannels),
	}
	// A resampler between equal rates passes samples through and has no filter to scale.
	if micRate != Rate {
		p.micRS.Headroom(float32(math.Pow(10, micBoostDB/20)))
	}

	if err := p.start(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *paired) start() error {
	device, err := referenceDevice()
	if err != nil {
		return fmt.Errorf("reference: %w", err)
	}
	ref, err := alsa.Open(Card, device, alsa.Config{
		Channels:   refChannels,
		Rate:       refRate,
		Format:     alsa.FormatS16LE,
		Bits:       16,
		PeriodSize: refPeriod,
		Periods:    refPeriods,
	})
	if err != nil {
		return fmt.Errorf("reference: %w", err)
	}

	var mics *alsa.Capture
	openMics := func() error {
		var err error
		mics, err = alsa.Open(Card, micDevice, alsa.Config{
			Channels:   micChannels,
			Rate:       micRate,
			Format:     alsa.FormatS32LE,
			Bits:       32,
			PeriodSize: micPeriod,
			Periods:    micPeriods,
		})
		return err
	}
	if alignReference {
		err = drainWhile(ref, p.refRaw, openMics)
	} else {
		err = openMics()
	}
	if err != nil {
		if mics != nil {
			_ = mics.Close()
		}
		_ = ref.Close()
		return fmt.Errorf("microphones: %w", err)
	}

	p.ref, p.mics = ref, mics
	if alignReference {
		if err := align(ref, mics, p.refRaw, p.micRaw); err != nil {
			p.stop()
			return fmt.Errorf("aligning the reference: %w", err)
		}
	}
	return nil
}

// drainWhile keeps ref from overrunning while open runs: the microphones take longer to open than ref can buffer.
func drainWhile(ref pcm, buf []byte, open func() error) error {
	opened := make(chan struct{})
	drained := make(chan error, 1)
	go func() {
		for {
			select {
			case <-opened:
				drained <- nil
				return
			default:
			}
			if _, err := ref.Read(buf); err != nil && !errors.Is(err, alsa.ErrOverrun) {
				drained <- fmt.Errorf("draining the reference: %w", err)
				return
			}
		}
	}()

	err := open()
	close(opened)
	return errors.Join(err, <-drained)
}

const alignTries = 3

// align drops the older audio from whichever stream holds more of it, so both start at the same moment.
func align(ref, mics pcm, refRaw, micRaw []byte) error {
	var err error
	for range alignTries {
		if err = alignOnce(ref, mics, refRaw, micRaw); !errors.Is(err, alsa.ErrOverrun) {
			return err
		}
	}
	return err
}

func alignOnce(ref, mics pcm, refRaw, micRaw []byte) error {
	refs, err := pending(ref, refRaw)
	if err != nil {
		return err
	}
	held, err := pending(mics, micRaw)
	if err != nil {
		return err
	}
	dropRef, dropMics := surplus(refs, held)
	if err := discard(ref, refRaw, dropRef, refChannels*2); err != nil {
		return err
	}
	return discard(mics, micRaw, dropMics, micChannels*4)
}

// pending is how many frames p holds unread. A stream that has overrun only restarts when it is read.
func pending(p pcm, buf []byte) (int, error) {
	n, err := p.Delay()
	if errors.Is(err, syscall.EPIPE) {
		if _, err := p.Read(buf); err != nil {
			return 0, err
		}
		return 0, alsa.ErrOverrun
	}
	return n, err
}

func discard(p pcm, buf []byte, frames, frameBytes int) error {
	for left := frames * frameBytes; left > 0; {
		n, err := p.Read(buf[:min(left, len(buf))])
		if err != nil {
			return err
		}
		left -= n
	}
	return nil
}

// surplus is how many frames to drop from each stream so an echo never precedes its reference.
func surplus(refs, mics int) (dropRef, dropMics int) {
	d := refs - mics*refRate/micRate + refRate*alignGuardMS/1000
	if d < 0 {
		return 0, -d * micRate / refRate
	}
	return d, 0
}

// sample narrows a 32-bit slot to 16 bits, saturating where micShift keeps more than the top half.
func sample(slot uint32) int16 {
	return int16(min(max(int32(slot)>>micShift, math.MinInt16), math.MaxInt16))
}

func (p *paired) restart() error {
	p.stop()
	p.micRS.Reset()
	p.refRS.Reset()
	p.micOut, p.refOut = p.micOut[:0], p.refOut[:0]
	return p.start()
}

func (p *paired) Read(buf []byte) (int, error) {
	const frameBytes = Channels * Bits / 8

	frames := len(buf) / frameBytes
	for len(p.micOut) < frames*micChannels || len(p.refOut) < frames*refChannels {
		if err := p.fill(); err != nil {
			return 0, err
		}
	}

	for f := range frames {
		out := buf[f*frameBytes:]
		for c := range micChannels {
			putS24(out[3*c:], p.micOut[f*micChannels+c])
		}
		for c := range refChannels {
			putS24(out[3*(Mics+c):], p.refOut[f*refChannels+c])
		}
	}

	p.micOut = append(p.micOut[:0], p.micOut[frames*micChannels:]...)
	p.refOut = append(p.refOut[:0], p.refOut[frames*refChannels:]...)
	return frames * frameBytes, nil
}

func (p *paired) Delay() (int, error) {
	if p.mics == nil {
		return 0, errors.New("mic: the paired capture is not open")
	}
	held, err := p.mics.Delay()
	if err != nil {
		return 0, err
	}
	return held*Rate/micRate + len(p.micOut)/micChannels, nil
}

func (p *paired) fill() error {
	if err := p.read(p.ref, p.refRaw); err != nil {
		return err
	}
	if err := p.read(p.mics, p.micRaw); err != nil {
		return err
	}

	for i := range p.refIn {
		p.refIn[i] = int16(binary.LittleEndian.Uint16(p.refRaw[2*i:]))
	}
	for i := range p.micIn {
		p.micIn[i] = sample(binary.LittleEndian.Uint32(p.micRaw[4*i:]))
	}

	p.micOut = append(p.micOut, p.micRS.Run(p.micIn)...)
	p.refOut = append(p.refOut, p.refRS.Run(p.refIn)...)
	return nil
}

func (p *paired) read(from pcm, buf []byte) error {
	for got := 0; got < len(buf); {
		n, err := from.Read(buf[got:])
		if errors.Is(err, alsa.ErrOverrun) {
			if rerr := p.restart(); rerr != nil {
				return fmt.Errorf("mic: restarting the paired capture: %w", rerr)
			}
			return alsa.ErrOverrun
		}
		if err != nil {
			return err
		}
		got += n
	}
	return nil
}

func (p *paired) stop() {
	if p.ref != nil {
		_ = p.ref.Close()
	}
	if p.mics != nil {
		_ = p.mics.Close()
	}
	p.ref, p.mics = nil, nil
}

func (p *paired) Close() error {
	p.stop()
	return nil
}

func putS24(b []byte, v int16) {
	s := int32(v) << 8
	b[0], b[1], b[2] = byte(s), byte(s>>8), byte(s>>16)
}
