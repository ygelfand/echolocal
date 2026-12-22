//go:build board_donut

package speaker

const (
	// The TAS2770's AMP_LEVEL: 0-20 is 11-21 dBV in 0.5 dB steps, and the vendor leaves it at 16.
	ampLevel      = "DAC Playback Volume"
	ampLevelStock = 16

	// The TAS2770's digital volume: 255 is 0 dB, 0 mutes it, which is how the vendor plays to the jack alone.
	ampVolume     = "PCM Playback Volume"
	ampVolumeFull = 255
)

func GainRange() (lo, hi int, ok bool) { return 0, 0, false }

// The interconnect and jack switches of the vendor's mixer_paths.xml have not been read from a donut yet.
func sequencesFor(func(control string) bool) sequences {
	muted := []kctl{{name: ampVolume, level: 0}}
	return sequences{
		init:  []kctl{{name: ampLevel, level: ampLevelStock}, {name: ampVolume, level: 0}},
		on:    []kctl{{name: ampVolume, level: ampVolumeFull}},
		off:   muted,
		path:  map[Output][]kctl{OutputHeadphone: muted},
		close: muted,
	}
}
