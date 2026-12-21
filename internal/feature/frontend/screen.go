//go:build !board_biscuit

package frontend

import (
	"image"
	"net/http"

	"github.com/ygelfand/libcountertop/pkg/display/desktop"
	"github.com/ygelfand/libcountertop/pkg/input/textentry"
	"github.com/ygelfand/libcountertop/pkg/input/touch"
	"github.com/ygelfand/libcountertop/pkg/runtime/control/screencmd"
	"github.com/ygelfand/libcountertop/pkg/runtime/webapi"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	"github.com/ygelfand/echolocal/internal/feature/iptv"
	"github.com/ygelfand/echolocal/internal/hardware/display"
	hwtouch "github.com/ygelfand/echolocal/internal/hardware/touch"
)

var shot = func() (image.Image, error) { return screencmd.Composed(display.Get()) }

func addDesktop(pages map[string]http.Handler, input *textentry.Controller) {
	pages["desktop"] = desktop.New(
		display.Get(),
		func(c touch.Contact) { hwtouch.Get().Feed(c) },
		input,
	)
}

// appGroups lets the web page edit the Apps screen's sections, on a device with a screen.
func appGroups() webapi.AppGroups { return apps.Get() }

func iptvPage() http.Handler { return iptv.Get().Handler() }
