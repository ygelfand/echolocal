package media

import (
	"github.com/ygelfand/libcountertop/pkg/media/pcm"

	"github.com/ygelfand/echolocal/internal/hardware/speaker"
)

func NewStream(sound *speaker.Driver, out *speaker.Player, changed func()) *pcm.Stream {
	return pcm.New(pcm.Options{
		Sink:        out,
		Rate:        speaker.Rate,
		Channels:    speaker.Channels,
		Changed:     changed,
		Arbitration: sound.Backgrounds(),
	})
}
