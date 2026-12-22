//go:build board_donut

package mic

import "github.com/ygelfand/echolocal/internal/lib/subband"

const (
	Channels = micChannels + refChannels
	Mics     = micChannels
)

const CenterMic = 0

// Four mics and no centre one: not the ring beam.go models.
const delaySum = false

// donut's AFE.cfg has not been read yet, so no vendor front end is claimed.
var tunings []subband.Tuning

const lowCutHz = 100
