package profile

import (
	"github.com/ygelfand/echolocal/internal/android/services"
	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/host/sysimg"
)

// donut is the 3rd-generation Echo Dot of 2018.
var donut = Profile{
	Board:  board.Donut,
	System: sysimg.Donut,

	Disable: append([]string{
		"ace_messaging",
		"credmgrsvc",
		"demo_d3",
		"fmonitor",
		"gadgetsd",
		"GoogleOtaAgent",
		"inloc_service",
		"oobed_on_press",
		"oobed_on_no_nw",
		"update_engine",
	}, services.Disabled...),
	Enable: services.Enabled,
}
