//go:build !noscreen

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/browserapp"
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	featurebrowser "github.com/ygelfand/echolocal/internal/feature/browser"
	"github.com/ygelfand/echolocal/internal/feature/shell"
)

func extendBrowser(look *widgets.UI, o *screens.Options, _ func() *screens.App) {
	browser := browserapp.New(browserapp.Options{
		UI:      look,
		Shell:   shell.Get(),
		Browser: featurebrowser.Get(),
		Apps:    apps.Get().Apps,
		Redraw:  func() { shell.Get().Redraw() },
	})
	apps.Get().Add(browser.App())
	o.Views = append(o.Views, browser.Screen)
}
