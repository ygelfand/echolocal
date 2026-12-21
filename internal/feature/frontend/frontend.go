package frontend

import (
	"context"
	"net/http"
	"sync"

	sharedtimer "github.com/ygelfand/libcountertop/pkg/assistant/timer"
	"github.com/ygelfand/libcountertop/pkg/homeassistant/people"
	"github.com/ygelfand/libcountertop/pkg/input/textentry"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/webapi"
	"github.com/ygelfand/libcountertop/pkg/runtime/webui"

	"github.com/ygelfand/echolocal/internal/brand"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/alarm"
	"github.com/ygelfand/echolocal/internal/feature/alerts"
	"github.com/ygelfand/echolocal/internal/feature/api"
	"github.com/ygelfand/echolocal/internal/feature/broadcast"
	"github.com/ygelfand/echolocal/internal/feature/call"
	"github.com/ygelfand/echolocal/internal/feature/dhcp"
	"github.com/ygelfand/echolocal/internal/feature/discovery"
	"github.com/ygelfand/echolocal/internal/feature/feedback"
	"github.com/ygelfand/echolocal/internal/feature/firmware"
	"github.com/ygelfand/echolocal/internal/feature/homeassistant"
	"github.com/ygelfand/echolocal/internal/feature/network"
	"github.com/ygelfand/echolocal/internal/feature/timer"
	"github.com/ygelfand/echolocal/internal/feature/voicematch"
	"github.com/ygelfand/echolocal/internal/feature/web"
	"github.com/ygelfand/echolocal/internal/layout"
	"github.com/ygelfand/echolocal/internal/logging"
)

type componentFrontend struct{ *webapi.API }

func (c componentFrontend) Restore(cfg config.Config) { c.API.Restore(cfg.Frontend) }

var get = sync.OnceValue(func() *webapi.API {
	pages := map[string]http.Handler{
		"alarms":    alarm.Get().Handler(alerts.Get().Tones),
		"timers":    sharedtimer.Handler(timer.Get()),
		"call":      call.Get().Handler(discovery.Get().Peers),
		"broadcast": broadcast.Get().WebHandler(),
		"voices":    voicematch.Get().Handler(householdPeople),
	}
	input := &textentry.Controller{}
	addDesktop(pages, input)
	a := webapi.New(webapi.Options{
		Settings: config.FrontendSection,
		Registry: &component.Settings,
		States:   api.Get(),
		Device:   device,
		DeviceID: component.DeviceFrontend,
		Logo:     webapi.Logo{Light: brand.LogoLight, Dark: brand.LogoDark},
		Pages:    pages,
		LogTag:   layout.LogTag,
		Screen:   shot,
		Input:    input,
		Fired:    &component.Fire,
		Address: func() string {
			if lease := dhcp.Get().Lease(); lease != nil {
				return lease.Address.IP.String()
			}
			return ""
		},
		Wifi:     network.Get().Wifi(),
		Firmware: firmware.Get(),
		Sounds: map[string]webapi.Sounds{
			"feedback": feedback.Get(),
			"alerts":   alerts.Get(),
		},
		Tones:     alerts.Get(),
		AppGroups: appGroups(),
		IPTV:      iptvPage(),
		Logging:   logging.Levels,
	})
	component.Settings.Add(a.Controls())
	return a
})

func Get() *webapi.API { return get() }

var handler = sync.OnceValue(func() http.Handler { return Get().Handler() })

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentFrontend { return componentFrontend{Get()} },
	)
	web.Get().HandlePublic(
		webapi.Prefix+"/*",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler().ServeHTTP(w, r)
		}),
	)
	web.Get().PublicRoot(webui.Handler())
}

func householdPeople(ctx context.Context) ([]people.Person, error) {
	return people.List(ctx, homeassistant.Get())
}

func device() webapi.Device {
	b := component.Board()
	return webapi.Device{
		ID:      discovery.ID(),
		Name:    config.Get().Device.Name,
		Model:   b.Model,
		Board:   b.Codename,
		Version: layout.Version,
	}
}
