//go:build board_donut

package mic

import "github.com/ygelfand/echolocal/internal/lib/subband"

const (
	Channels = micChannels + refChannels
	Mics     = micChannels
)

const CenterMic = 0

// The driver also lists ADC_C and ADC_D, which donut does not have.
var adcs = []string{"A", "B"}

// Four mics and no centre one: not the ring beam.go models.
const delaySum = false

// donut also ships a coefs_FBF_08.cfg its AFE.cfg does not name.
var tunings = []subband.Tuning{subband.DonutFBFV2}

// AFE.cfg "HPF 80Hz @ 16K".
const lowCutHz = 80
