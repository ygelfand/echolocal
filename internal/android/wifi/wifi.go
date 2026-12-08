package wifi

import (
	"github.com/ygelfand/libcountertop/pkg/host/adb"
	"github.com/ygelfand/libcountertop/pkg/host/wifisetup"

	"github.com/ygelfand/echolocal/internal/layout"
)

func On(d *adb.Device) wifisetup.Supplicant {
	return wifisetup.Supplicant{
		Device:  d,
		Sockets: layout.WifiSockets,
		Iface:   layout.WifiIface,
		DHCP:    layout.DHCPService,
	}
}
