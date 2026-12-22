//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/iptvapp"
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/apps"
	featureiptv "github.com/ygelfand/echolocal/internal/feature/iptv"
	"github.com/ygelfand/echolocal/internal/feature/shell"
)

func extendIPTV(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	tv := iptvapp.New(iptvapp.Options{
		UI:      look,
		Shell:   shell.Get(),
		IPTV:    featureiptv.Get(),
		Clock24: func() bool { return config.Get().Screen.Hours == schema.TwentyFourHour },
		Redraw:  func() { shell.Get().Redraw() },
	})
	apps.Get().Add(tv.App())
	o.Views = append(o.Views, tv.Screen)
	o.Channels = tv
}
