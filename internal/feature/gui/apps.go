//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/dashboards"
)

func extendApps(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	o.Views = append(o.Views, dashboards.Get().Screens(look), apps.Get().Screens(look))
}
