//go:build !board_biscuit

package all

import (
	_ "github.com/ygelfand/echolocal/internal/feature/apps"
	_ "github.com/ygelfand/echolocal/internal/feature/assistant"
	_ "github.com/ygelfand/echolocal/internal/feature/brightness"
	_ "github.com/ygelfand/echolocal/internal/feature/cameras"
	_ "github.com/ygelfand/echolocal/internal/feature/commands"
	_ "github.com/ygelfand/echolocal/internal/feature/dashboard"
	_ "github.com/ygelfand/echolocal/internal/feature/doorbell"
	_ "github.com/ygelfand/echolocal/internal/feature/drawer"
	_ "github.com/ygelfand/echolocal/internal/feature/drm"
	_ "github.com/ygelfand/echolocal/internal/feature/gui"
	_ "github.com/ygelfand/echolocal/internal/feature/homealarm"
	_ "github.com/ygelfand/echolocal/internal/feature/homeassistant"
	_ "github.com/ygelfand/echolocal/internal/feature/idle"
	_ "github.com/ygelfand/echolocal/internal/feature/message"
	_ "github.com/ygelfand/echolocal/internal/feature/poster"
	_ "github.com/ygelfand/echolocal/internal/feature/privacy"
	_ "github.com/ygelfand/echolocal/internal/feature/screen"
	_ "github.com/ygelfand/echolocal/internal/feature/settings"
	_ "github.com/ygelfand/echolocal/internal/feature/splash"
	_ "github.com/ygelfand/echolocal/internal/feature/states"
	_ "github.com/ygelfand/echolocal/internal/feature/tessera"
	_ "github.com/ygelfand/echolocal/internal/feature/thermostat"
	_ "github.com/ygelfand/echolocal/internal/feature/visuals"
	_ "github.com/ygelfand/echolocal/internal/feature/volume"
	_ "github.com/ygelfand/echolocal/internal/feature/weather"
	_ "github.com/ygelfand/echolocal/internal/feature/web"
	_ "github.com/ygelfand/echolocal/internal/hardware/display"
	_ "github.com/ygelfand/echolocal/internal/hardware/touch"
)
