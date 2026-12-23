//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/stremioapp"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	featurestremio "github.com/ygelfand/echolocal/internal/feature/stremio"
)

func extendStremio(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	movies := stremioapp.New(stremioapp.Options{
		UI:      look,
		Shell:   shell.Get(),
		Stremio: featurestremio.Get(),
		Redraw:  func() { shell.Get().Redraw() },
	})
	apps.Get().Add(movies.App())
	o.Views = append(o.Views, movies.Screen)
}
