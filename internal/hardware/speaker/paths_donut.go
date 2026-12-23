//go:build board_donut

package speaker

const (
	// The TAS2770's AMP_LEVEL: 0-20 is 11-21 dBV in 0.5 dB steps, and the vendor leaves it at 16.
	ampLevel      = "DAC Playback Volume"
	ampLevelStock = 16

	// The TAS2770's digital volume: 255 is 0 dB, 0 mutes it.
	ampVolume     = "PCM Playback Volume"
	ampVolumeFull = 255

	// DL1 to the TAS2770, and to the SoC's own codec, which drives the 3.5 mm jack.
	ampFeed   = "I2S O03_O04 Switch"
	codecFeed = "INT ADDA O03_O04 Switch"

	jackVolume = "Audio Amp Playback Volume"
	jackMux    = "HPOUT Mux"
	lineMux    = "LINEOUT Mux"
)

func GainRange() (lo, hi int, ok bool) { return 0, 0, false }

var ampOffSequence = []kctl{
	{name: ampVolume, level: 0},
	{name: ampFeed, value: "Off"},
}

// The vendor's mixer_paths.xml: the DL1 routes of its initial block, then its normal-playback paths.
func sequencesFor(func(control string) bool) sequences {
	return sequences{
		// The kernel has "no backend DAIs enabled for DL1 Playback" until these are on.
		before: []kctl{
			{name: "O03 I05 Switch", value: "On"},
			{name: "O04 I06 Switch", value: "On"},
			{name: codecFeed, value: "On"},
			{name: ampVolume, level: 0},
			{name: ampFeed, value: "On"},
		},
		init: []kctl{
			{name: ampLevel, level: ampLevelStock},
			{name: ampVolume, level: 0},
		},
		on: []kctl{
			{name: ampFeed, value: "On"},
			{name: ampVolume, level: ampVolumeFull},
		},
		off: ampOffSequence,
		path: map[Output][]kctl{
			OutputSpeaker: {
				{name: jackVolume, level: 0},
				{name: jackMux, value: "OPEN"},
				{name: lineMux, value: "VOICE_AMP"},
			},
			OutputHeadphone: append([]kctl{
				{name: lineMux, value: "OPEN"},
				{name: jackVolume, level: 3},
				{name: jackMux, value: "AUDIO_AMP"},
			}, ampOffSequence...),
		},
		close: append([]kctl{
			{name: jackMux, value: "OPEN"},
			{name: lineMux, value: "OPEN"},
		}, ampOffSequence...),
	}
}
