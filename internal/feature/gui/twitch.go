//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/twitchapp"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	featuretwitch "github.com/ygelfand/echolocal/internal/feature/twitch"
)

func extendTwitch(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	tv := twitchapp.New(twitchapp.Options{
		UI:     look,
		Shell:  shell.Get(),
		Twitch: featuretwitch.Get(),
		Redraw: func() { shell.Get().Redraw() },
	})
	apps.Get().Add(tv.App())
	o.Views = append(o.Views, tv.Screen)
	o.VideoLayers = append(o.VideoLayers, tv.VideoLayer)
}
