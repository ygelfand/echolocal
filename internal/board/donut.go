package board

import (
	"github.com/ygelfand/echolocal/internal/layout"
	"github.com/ygelfand/echolocal/internal/lib/asp"
)

// Donut is the 3rd-generation Echo Dot of 2018.
var Donut = Board{
	Device:       "donut_puffin",
	Codename:     "donut",
	OwnBuild:     true,
	Slotted:      true,
	SystemAsRoot: true,
	SignalsBoot:  true,
	RecoveryAIO:  true,
	Model:        "Echo Dot 3 (donut)",
	DefaultName:  "Echo Dot",
	Caps:         Ring | HeadphoneJack,
	NativeAPI:    25,
	RadioZone:    "wifi_temp",
	LuxInput:     "/sys/bus/iio/devices/iio:device*/in_illuminance0_input",

	// biscuit's file names, with 2048-tap filters.
	Tuning: asp.Files{
		EQ:      Biscuit.Tuning.EQ,
		Limiter: Biscuit.Tuning.Limiter,
		Taps:    2048,
	},

	MuteDir: "/sys/devices/platform/gpio-privacy",

	// Seen on NS65741: down and up within 60µs, 0.1-0.2 s after the state file changes, also when software cuts.
	MuteReports: true,

	// Seen on NS65741: killed by signal 6 within 0.2 s of every message.
	DHCPAborts: true,

	Service:     "/system/bin/ledcontroller",
	ServiceName: "ledcontroller",
	StockLabel:  "u:object_r:ledcontroller_exec:s0",
	BootHooks:   []string{layout.StartAnimation, layout.StopAnimation},

	FirewallHook: "/system/bin/debug_firewall.sh",
}
