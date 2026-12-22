package board

import "github.com/ygelfand/echolocal/internal/layout"

// Donut is the 3rd-generation Echo Dot of 2018. There is no installer profile for it yet.
var Donut = Board{
	Device:       "donut_puffin",
	Codename:     "donut",
	Slotted:      true,
	SystemAsRoot: true,
	SignalsBoot:  true,
	Model:        "Echo Dot 3 (donut)",
	DefaultName:  "Echo Dot",
	Caps:         Ring | HeadphoneJack,
	NativeAPI:    25,
	RadioZone:    "wifi_temp",
	Tuning:       Biscuit.Tuning,

	MuteDir: "/sys/devices/platform/gpio-privacy",

	Service:     "/system/bin/ledcontroller",
	ServiceName: "ledcontroller",
	StockLabel:  "u:object_r:ledd_exec:s0",
	BootHooks:   []string{layout.StartAnimation, layout.StopAnimation},
}
