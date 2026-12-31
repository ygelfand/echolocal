//go:build !noscreen

package browser

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/browserapp"

	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/chromecast"
	"github.com/ygelfand/echolocal/internal/feature/product"
)

var Get = sync.OnceValue(func() *browserapp.Browser {
	return browserapp.Build(product.Get(), browserapp.BrowserOptions{
		Settings: config.BrowserSection,
		Engine:   chromecast.Engine(),
	})
})
