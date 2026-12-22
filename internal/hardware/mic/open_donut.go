//go:build board_donut

package mic

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/audio/alsa"
)

const (
	// Device 1 is TDM_Capture, the two TLV320AIC3101s. Opened at 48 kHz it repeats samples; the vendor opens it at 16.
	micDevice   = 1
	micChannels = 4
	refChannels = 2

	micRate   = 16000
	micPeriod = micRate / 100
	refRate   = 48000
	refPeriod = refRate / 100

	micPeriods = 16
	refPeriods = 10

	// Measured on donut: 24-bit samples in the high bits of each 32-bit slot. Two bits short of the top half is
	// AFE.cfg's MicBoostdB of 12.
	micShift   = 14
	micBoostDB = 0

	alignReference = true
	// Covers the reference resampler's 0.6 ms delay and the granularity of the two DMA positions.
	alignGuardMS = 3
)

// The loopback of DL1, what the speaker is fed.
const refName = "DL1_AWB_Record"

const pcmList = "/proc/asound/pcm"

// The kernel has "no backend DAIs enabled for Ref In Capture" until these are on. Amazon's mixer service set them.
var captureSetup = []struct {
	name  string
	value uint32
}{
	{"O05 I05 Switch", 1},
	{"O06 I06 Switch", 1},
}

func setupConverter() {
	m, err := alsa.OpenMixer(Card)
	if err != nil {
		slog.Error("opening the mixer failed", "err", err)
		return
	}
	defer m.Close()

	for _, c := range captureSetup {
		if err := m.SetInt(c.name, c.value); err != nil {
			slog.Error("setting up the microphones failed", "control", c.name, "err", err)
		}
	}
}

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
		if !ok || !strings.HasPrefix(strings.TrimSpace(rest), name) ||
			!strings.Contains(rest, "capture") {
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
