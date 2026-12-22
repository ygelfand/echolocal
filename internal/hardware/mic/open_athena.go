//go:build board_athena

package mic

const (
	micDevice   = 17
	micChannels = 4
	refDevice   = 9
	refChannels = 2

	micRate   = 48000
	micPeriod = micRate / 100
	refRate   = 96000
	refPeriod = refRate / 100

	// Device 17's DMA block is 48 KB: a 64 KB ring faulted the kernel 48 KB in.
	micPeriods = 6
	refPeriods = 4

	// Measured on athena: 24-bit samples in the low bits of each 32-bit slot.
	micShift = 8

	alignReference = false
	alignGuardMS   = 0

	// AFE.cfg MicBoostdB.
	micBoostDB = 5.89
)

func referenceDevice() (int, error) { return refDevice, nil }
