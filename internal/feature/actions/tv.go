//go:build !board_biscuit

package actions

import (
	"github.com/ygelfand/libcountertop/pkg/homeassistant/yttv"
	"github.com/ygelfand/libcountertop/pkg/media/xtream"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/echolocal/internal/feature/iptv"
	"github.com/ygelfand/echolocal/internal/feature/media"
	"github.com/ygelfand/echolocal/internal/feature/tv"
)

func (a *Actions) addTV() {
	a.reg.Add(tv.Get().VoiceAction(tvService(schema.TVYouTube), xtream.Ending))
	a.reg.Add(iptv.Get().VoiceAction(tvService(schema.TVIPTV), yttv.Ending))
	media.Card().Changed.Listen(func(struct{}) { a.Declare() })
}

func tvService(s schema.TVService) func() bool {
	return func() bool { return media.Card().TV() == s }
}
