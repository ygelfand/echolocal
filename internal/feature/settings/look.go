//go:build !noscreen

package settings

import (
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"

	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/ui/visual"
)

func lookPages() *sharedsettings.LookPages {
	return sharedsettings.NewLookPages(
		sharedsettings.LookDependencies{
			Preferences: preferences(),
			Shell:       shell.Get(),
			Thumbnail:   visual.Thumbs().Fit,
			Previews:    previewKit(),
		},
	)
}
