//go:build !board_biscuit

package settings

import (
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwareview"

	echoui "github.com/ygelfand/echolocal/internal/ui"
)

func modeMarks() sharedsettings.ModeMarks {
	return sharedsettings.ModeMarks{
		Tessera: firmwareview.Mark,
		Native:  sharedsettings.Themed(echoui.Logo().Light, echoui.Logo().Dark),
	}
}
