//go:build !board_biscuit

package dashboards

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/homeassistant/customdashboards"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/lovelace"
	"github.com/ygelfand/echolocal/internal/feature/product"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/feature/tessera"
)

func init() {
	component.Register(
		sharedcomponent.Device,
		Get,
		sharedcomponent.Order(35),
		component.Needs(board.Panel),
	)
}

type Dashboards struct{ *customdashboards.Dashboards }

var Get = sync.OnceValue(func() *Dashboards {
	return &Dashboards{customdashboards.Build(
		product.Get(),
		config.DashboardsSection,
		lovelace.Get(),
		tessera.Firmware(),
		shell.Get(),
		apps.Get().Apps,
	)}
})

func (d *Dashboards) Restore(config.Config) { d.Dashboards.Restore() }
