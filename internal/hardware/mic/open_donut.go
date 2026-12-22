//go:build board_donut

package mic

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	// Device 1 is TDM_Capture, the two TLV320AIC3101s; it records at 16, 48 and 96 kHz.
	micDevice   = 1
	micChannels = 4
	refChannels = 2

	// Both at the playback rate, so one resampler delay applies to the microphones and the reference.
	micRate   = 48000
	micPeriod = micRate / 100
	refRate   = 48000
	refPeriod = refRate / 100

	micPeriods = 6
	refPeriods = 6

	// Not measured on a donut yet: assumes samples left-justified in their 32-bit slots.
	micShift = 16

	// AFE.cfg MicBoostdB.
	micBoostDB = 12
)

// The loopback of DL1, what the speaker is fed.
const refName = "DL1_AWB_Record"

const pcmList = "/proc/asound/pcm"

func setupConverter() {}

func referenceDevice() (int, error) {
	b, err := os.ReadFile(pcmList)
	if err != nil {
		return 0, err
	}
	return captureNamed(string(b), refName)
}

// A line of /proc/asound/pcm reads "00-01: TDM_Capture : capture 1".
func captureNamed(list, name string) (int, error) {
	for line := range strings.Lines(list) {
		id, rest, ok := strings.Cut(line, ": ")
		if !ok || !strings.HasPrefix(strings.TrimSpace(rest), name) || !strings.Contains(rest, "capture") {
			continue
		}
		card, device, ok := strings.Cut(id, "-")
		if !ok {
			continue
		}
		if c, err := strconv.Atoi(card); err != nil || c != Card {
			continue
		}
		return strconv.Atoi(device)
	}
	return 0, fmt.Errorf("mic: no capture device named %s", name)
}
