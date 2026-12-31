//go:build !noscreen

package settings

import (
	"github.com/ygelfand/libcountertop/pkg/display/browserapp"
	"github.com/ygelfand/libcountertop/pkg/display/iptvapp"
	"github.com/ygelfand/libcountertop/pkg/display/jellyfinapp"
	"github.com/ygelfand/libcountertop/pkg/display/plexapp"
	sharedrecipes "github.com/ygelfand/libcountertop/pkg/display/recipes"
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	sharedshell "github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/stremioapp"
	"github.com/ygelfand/libcountertop/pkg/display/twitchapp"
	"github.com/ygelfand/libcountertop/pkg/say"

	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/a2dp"
	"github.com/ygelfand/echolocal/internal/feature/airplay"
	"github.com/ygelfand/echolocal/internal/feature/bluetooth"
	"github.com/ygelfand/echolocal/internal/feature/browser"
	"github.com/ygelfand/echolocal/internal/feature/chromecast"
	"github.com/ygelfand/echolocal/internal/feature/iptv"
	"github.com/ygelfand/echolocal/internal/feature/jellyfin"
	"github.com/ygelfand/echolocal/internal/feature/plex"
	"github.com/ygelfand/echolocal/internal/feature/recipes"
	"github.com/ygelfand/echolocal/internal/feature/sendspin"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/feature/stremio"
	"github.com/ygelfand/echolocal/internal/feature/twitch"
)

func featuresPage() *sharedshell.Page {
	return sharedsettings.FeaturesPage(func() []sharedsettings.Feature {
		c := config.Get()
		return []sharedsettings.Feature{
			{Key: "features.sendspin", On: c.Sendspin.Enabled, Set: sendspin.Get().SetEnabled},
			{Key: "features.cast", On: c.Cast.Receiver, Set: chromecast.Get().SetReceiver},
			{
				Key: "features.groups",
				Page: func() sharedshell.View {
					return sharedsettings.SpeakerGroupsPage(chromecast.Get())
				},
			},
			{Key: "features.dial", Page: func() sharedshell.View { return dialPage() }},
			{Key: "features.airplay", Page: func() sharedshell.View { return airplayPage() }},
			{Key: "call.settings", Page: func() sharedshell.View { return callsPage() }},
			{Key: "features.proxy", Page: func() sharedshell.View { return proxyPage() }},
			{
				Key: "features.speaker",
				Page: func() sharedshell.View {
					return sharedsettings.BluetoothSpeakerPage(a2dp.Get())
				},
			},
			{
				Key: "features.output",
				Page: func() sharedshell.View {
					return sharedsettings.NewBluetoothOutPage(a2dp.Get(), shell.Get()).Page()
				},
			},
			{Key: "features.rtsp", Page: func() sharedshell.View { return streamPage() }},
			{
				Key: "features.mealie",
				Page: func() sharedshell.View {
					return sharedrecipes.SettingsPage(recipes.Get())
				},
			},
			{
				Key: "features.plex",
				Page: func() sharedshell.View {
					return plexapp.SettingsPage(plex.Get(), shell.Get())
				},
			},
			{
				Key: "features.twitch",
				Page: func() sharedshell.View {
					return twitchapp.SettingsPage(twitch.Get(), shell.Get())
				},
			},
			{
				Key: "features.jellyfin",
				Page: func() sharedshell.View {
					return jellyfinapp.SettingsPage(jellyfin.Get(), shell.Get())
				},
			},
			{
				Key: "features.stremio",
				Page: func() sharedshell.View {
					return stremioapp.SettingsPage(stremio.Get(), shell.Get())
				},
			},
			{
				Key: "features.browser",
				Page: func() sharedshell.View {
					return browserapp.SettingsPage(browser.Get(), shell.Get())
				},
			},
			{
				Key:  "features.iptv",
				Page: func() sharedshell.View { return iptvapp.SettingsPage(iptv.Get()) },
			},
		}
	}, shell.Get().Push)
}

func dialPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.dial"), chromecast.Dial().Settings())
}

func proxyPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.proxy"), bluetooth.Get().Controls())
}

func airplayPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.airplay"), airplay.Get().Settings())
}
