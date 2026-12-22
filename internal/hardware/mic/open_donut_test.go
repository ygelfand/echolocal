//go:build board_donut

package mic

import (
	"slices"
	"testing"

	"github.com/ygelfand/echolocal/internal/config"
)

// The layout is the kernel's; the device numbers other than 1 are made up.
const pcms = `00-00: MultiMedia1_PLayback snd-soc-dummy-dai-0 :  : playback 1
00-01: TDM_Capture snd-soc-dummy-dai-1 :  : capture 1
00-05: DL1_AWB_Record snd-soc-dummy-dai-5 :  : capture 1
`

func TestTheReferenceIsFoundByName(t *testing.T) {
	if got, err := captureNamed(pcms, refName); err != nil || got != 5 {
		t.Errorf("captureNamed(%s) = %d, %v; want 5", refName, got, err)
	}
	if got, err := captureNamed(pcms, "TDM_Capture"); err != nil || got != micDevice {
		t.Errorf("captureNamed(TDM_Capture) = %d, %v; want %d", got, err, micDevice)
	}
}

func TestAPlaybackDeviceIsNoReference(t *testing.T) {
	if got, err := captureNamed(pcms, "MultiMedia1_PLayback"); err == nil {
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
