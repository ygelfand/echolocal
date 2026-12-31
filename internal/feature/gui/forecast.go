//go:build !noscreen

package gui

import (
	"time"

	gogui "github.com/go-gui-org/go-gui/gui"

	"github.com/ygelfand/libcountertop/pkg/display/forecastview"
	"github.com/ygelfand/libcountertop/pkg/display/geometry"
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	sharedshell "github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/homeassistant"
	"github.com/ygelfand/echolocal/internal/feature/settings"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/feature/weather"
	"github.com/ygelfand/echolocal/internal/hardware/display"
	"github.com/ygelfand/echolocal/internal/hardware/gpu"
)

func extendForecast(look *widgets.UI, o *screens.Options, app func() *screens.App) {
	outlook := forecastview.New(forecastview.Options{
		UI:          look,
		Shell:       shell.Get(),
		GPU:         gpu.Get(),
		Orientation: func() geometry.Orientation { return display.Get().Orientation() },
		Weather:     weather.Get(),
		Home:        homeassistant.Get().Home,
		Visual:      config.VisualSection,
		Clock24: func() bool {
			return config.Get().Screen.Hours == schema.TwentyFourHour
		},
		Again:    func(w *gogui.Window, after time.Duration) { app().Again(w, after) },
		Gate:     func(w *gogui.Window) gogui.View { return app().Gate(w) },
		Settings: func() sharedshell.View { return settings.WeatherPage() },
	})
	apps.Get().Add(outlook.App())
	o.OpenForecast = outlook.Open
	o.Views = append(o.Views, outlook.Screen)
}
