//go:build board_donut

package mic

import (
	"errors"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ygelfand/libcountertop/pkg/audio/alsa"

	"github.com/ygelfand/echolocal/internal/config"
)

// From /proc/asound/pcm on a donut running NS65741.
const pcms = `00-00: HMDI_PLayback : playback 1
00-01: TDM_Capture : capture 1
00-04: BTCVSD_Capture snd-soc-dummy-dai-4 : playback 1 : capture 1
00-06: DL1_Playback : playback 1
00-07: DL1_AWB_Record : capture 1
`

func TestTheReferenceIsFoundByName(t *testing.T) {
	if got, err := captureNamed(pcms, refName); err != nil || got != 7 {
		t.Errorf("captureNamed(%s) = %d, %v; want 7", refName, got, err)
	}
	if got, err := captureNamed(pcms, "TDM_Capture"); err != nil || got != micDevice {
		t.Errorf("captureNamed(TDM_Capture) = %d, %v; want %d", got, err, micDevice)
	}
}

func TestAPlaybackDeviceIsNoReference(t *testing.T) {
	if got, err := captureNamed(pcms, "DL1_Playback"); err == nil {
		t.Errorf("captureNamed took playback device %d", got)
	}
}

func TestAMissingReferenceIsAnError(t *testing.T) {
	if _, err := captureNamed("", refName); err == nil {
		t.Error("captureNamed found a device in an empty list")
	}
}

// beam.go steers a 7-mic ring; donut's 4 mics are not one.
func TestDonutDoesNotOfferDelayAndSum(t *testing.T) {
	if slices.Contains(Mixings(), config.MixDelaySum) {
		t.Errorf("donut offers %v, want no delay and sum", Mixings())
	}
}

// fakePCM holds audio that keeps arriving, a millisecond per tick of the shared clock.
type fakePCM struct {
	mu         sync.Mutex
	frameBytes int
	held, size int
	head       int
	overran    bool
	overruns   int
}

func (f *fakePCM) arrive(frames int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.overran {
		return
	}
	f.held += frames
	if f.held > f.size {
		f.overran = true
	}
}

func (f *fakePCM) Delay() (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.overran {
		return 0, syscall.EPIPE
	}
	return f.held, nil
}

func (f *fakePCM) Read(buf []byte) (int, error) {
	want := len(buf) / f.frameBytes
	for {
		f.mu.Lock()
		if f.overran {
			f.overran, f.held = false, 0
			f.overruns++
			f.mu.Unlock()
			return 0, alsa.ErrOverrun
		}
		if f.held >= want {
			f.held -= want
			f.head += want
			f.mu.Unlock()
			return want * f.frameBytes, nil
		}
		f.held += refPeriod / 10
		f.mu.Unlock()
		time.Sleep(10 * time.Microsecond)
	}
}

func (f *fakePCM) Close() error { return nil }

func fakes(refs, held int) (ref, mics *fakePCM) {
	return &fakePCM{frameBytes: refChannels * 2, held: refs, size: refPeriod * refPeriods},
		&fakePCM{frameBytes: micChannels * 4, held: held, size: micPeriod * micPeriods}
}

func buffers() (refRaw, micRaw []byte) {
	return make([]byte, refPeriod*refChannels*2), make([]byte, micPeriod*micChannels*4)
}

func TestTheOlderStreamDropsItsSurplus(t *testing.T) {
	const guard = refRate * alignGuardMS / 1000
	for _, tt := range []struct{ refs, mics, dropRef, dropMics int }{
		{refs: 960, mics: 0, dropRef: 960 + guard},
		{refs: 960, mics: 160, dropRef: 480 + guard},
		{refs: 0, mics: 160, dropMics: 160 - guard*micRate/refRate},
		{refs: 480, mics: 1600, dropMics: 1440 - guard*micRate/refRate},
	} {
		ref, mics := fakes(tt.refs, tt.mics)
		refRaw, micRaw := buffers()
		if err := align(ref, mics, refRaw, micRaw); err != nil {
			t.Fatal(err)
		}
		if ref.head != tt.dropRef || mics.head != tt.dropMics {
			t.Errorf("refs %d, mics %d: dropped %d and %d, want %d and %d",
				tt.refs, tt.mics, ref.head, mics.head, tt.dropRef, tt.dropMics)
		}
	}
}

func TestAligningRestartsAStreamThatOverran(t *testing.T) {
	ref, mics := fakes(0, 160)
	ref.overran = true
	refRaw, micRaw := buffers()
	if err := align(ref, mics, refRaw, micRaw); err != nil {
		t.Fatalf("an overrun reference failed the alignment: %v", err)
	}
	if ref.overruns != 1 {
		t.Errorf("the reference restarted %d times, want 1", ref.overruns)
	}
}

// A donut's microphones took 110 ms to open, longer than the reference's 100 ms buffer.
func TestTheReferenceSurvivesASlowMicrophoneOpen(t *testing.T) {
	ref, _ := fakes(0, 0)
	refRaw, _ := buffers()
	err := drainWhile(ref, refRaw, func() error {
		for range 300 {
			ref.arrive(refRate / 1000)
			time.Sleep(time.Millisecond)
		}
		return nil
	})
	if err != nil || ref.overruns != 0 {
		t.Errorf("drained with error %v and %d overruns", err, ref.overruns)
	}
}

func TestAFailedMicrophoneOpenIsReported(t *testing.T) {
	ref, _ := fakes(0, 0)
	refRaw, _ := buffers()
	want := errors.New("busy")
	if err := drainWhile(ref, refRaw, func() error { return want }); !errors.Is(err, want) {
		t.Errorf("drainWhile = %v, want %v", err, want)
	}
}

func TestSamplesAreBoostedAndSaturate(t *testing.T) {
	for slot, want := range map[uint32]int16{
		0x00132d00: 0x4c,
		0xfffa2400: -24,
		0x7fffff00: 32767,
		0x80000000: -32768,
	} {
		if got := sample(slot); got != want {
			t.Errorf("sample(%#08x) = %d, want %d", slot, got, want)
		}
	}
}
