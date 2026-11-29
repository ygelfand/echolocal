package chromecast

import (
	"context"
	"log/slog"
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/media/dial"
	"github.com/ygelfand/libcountertop/pkg/media/dialreceiver"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/echolocal/internal/android/firewall"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/playout"
	"github.com/ygelfand/echolocal/internal/hardware/speaker"
	"github.com/ygelfand/echolocal/internal/layout"
)

func init() {
	component.Register(
		sharedcomponent.Device,
		func() *dialReceiver { return &dialReceiver{Dial()} },
		sharedcomponent.Order(62),
	)
}

var dialGet = sync.OnceValue(func() *dialreceiver.Receiver {
	r := dialreceiver.New(dialreceiver.Options{
		Settings:     config.DialSection,
		Cast:         config.CastSection,
		DeviceID:     component.DevicePlayback,
		Network:      network,
		Prefix:       "echolocal",
		Name:         deviceName,
		Manufacturer: layout.Manufacturer,
		Model:        component.Board().Model,
		Volume:       mediaVolume{},
		Video:        pictures(),
		Output: func(ended func()) playback.Output {
			o := playout.New()
			o.SetEnded(ended)
			return o
		},
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
		TV: youtubeTV(),
	})
	component.Settings.Add(r.Settings())
	return r
})

func Dial() *dialreceiver.Receiver { return dialGet() }

type dialReceiver struct{ *dialreceiver.Receiver }

func (r *dialReceiver) Run(ctx context.Context) error {
	if err := firewall.Allow(firewall.Dial, []int{dial.Port}, []int{dial.SSDPPort}); err != nil {
		slog.Error("opening the dial ports failed", "err", err)
	}
	return r.Receiver.Run(ctx)
}
