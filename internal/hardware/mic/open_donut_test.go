//go:build board_donut

package mic

import (
	"slices"
	"testing"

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

func TestTheReferenceDropsWhatPredatesTheMicrophones(t *testing.T) {
	const guard = refRate * alignGuardMS / 1000
	for _, tt := range []struct{ refs, mics, want int }{
		{refs: 960, mics: 0, want: 960 + guard},
		{refs: 960, mics: 160, want: 480 + guard},
		{refs: 0, mics: 160, want: 0},
	} {
		if got := surplus(tt.refs, tt.mics); got != tt.want {
			t.Errorf("surplus(%d, %d) = %d, want %d", tt.refs, tt.mics, got, tt.want)
		}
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
