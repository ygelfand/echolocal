package tessera

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/theme"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/settings/timezone"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwarerelay"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwareview"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/homeassistant"
	"github.com/ygelfand/echolocal/internal/feature/homecontrol"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/feature/states"
	"github.com/ygelfand/echolocal/internal/hardware/display"
	"github.com/ygelfand/echolocal/internal/layout"
)

func init() {
	component.Register(
		sharedcomponent.Network,
		Firmware,
		sharedcomponent.Order(96),
		component.Needs(board.Panel),
	)
}

var firmware = sync.OnceValue(func() *firmwareview.View {
	v := firmwareview.New(firmwareview.Options{
		Helper:   layout.TesseraHelper,
		Screen:   screen(),
		Panel:    display.Get().Size,
		Diagonal: component.Board().Diagonal,
		Language: func() string { return config.Get().Screen.Language },
		Grid: func() (int, int) {
			g := homecontrol.Get().Grid()
			return g.Columns, g.Rows
		},
		Theme:   func() theme.Theme { return widgets.Palette(config.Get().Screen) },
		Themed:  homecontrol.Get().Themed,
		Turn:    homecontrol.Get().Turn,
		Bottom:  homecontrol.Get().Bottom,
		Follow:  homecontrol.Get().Follow,
		Product: layout.Manufacturer,
		Board:   component.Board().Tessera.Board,
		Redraw:  shell.Get().Redraw,
	})
	home := homecontrol.Get()
	home.Redrawn.Listen(func(on bool) {
		v.Set(on)
		component.Reconnect.Emit(struct{}{})
	})
	display.Get().Attached.Listen(func(struct{}) { v.Set(home.Firmware()) })
	v.Set(home.Firmware())
	return v
})

func Firmware() *firmwareview.View { return firmware() }

func screen() func(upright bool) firmwareview.Screen {
	dashboard := firmwareview.Screen{
		Dir: layout.TesseraFirmwareDir,
		Relay: firmwarerelay.New(firmwarerelay.Options{
			Word:    "dashboard",
			Device:  component.DeviceDashboard,
			Port:    layout.TesseraPort,
			Node:    func() string { return layout.Slug(config.Get().Device.Name) },
			Zone:    func() string { return timezone.Spec(config.Get().Time) },
			Home:    homeassistant.Get(),
			States:  states.Get(),
			Changed: func() { component.Reconnect.Emit(struct{}{}) },
		}),
	}
	return func(bool) firmwareview.Screen { return dashboard }
}
