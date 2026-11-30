//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/jellyfinapp"
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	featurejellyfin "github.com/ygelfand/echolocal/internal/feature/jellyfin"
	"github.com/ygelfand/echolocal/internal/feature/shell"
)

func extendJellyfin(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	movies := jellyfinapp.New(jellyfinapp.Options{
		UI:       look,
		Shell:    shell.Get(),
		Jellyfin: featurejellyfin.Get(),
		Redraw:   func() { shell.Get().Redraw() },
	})
	apps.Get().Add(movies.App())
	o.Views = append(o.Views, movies.Screen)
}
