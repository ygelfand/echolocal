package installer

import (
	"testing"

	"github.com/ygelfand/echolocal/internal/host/profile"
	"github.com/ygelfand/echolocal/internal/host/sysimg"
)

func TestDroppingEnforceOffLeavesTheRestAlone(t *testing.T) {
	const stock = "import /init.base.rc\n\non early-init\n    start ueventd\n"

	if out, did := dropEnforceOff(stock); out != stock || len(did) != 0 {
		t.Errorf("changed an init.rc that never turned selinux off: %q", out)
	}
	if out, did := dropEnforceOff(stock + enforceOffBlock); out != stock || len(did) != 1 {
		t.Errorf("got %q, want the stock file back", out)
	}
}

func TestOnlyDonutKeepsSELinuxOn(t *testing.T) {
	for name, layout := range map[string]sysimg.Layout{
		"biscuit": sysimg.Biscuit, "radar": sysimg.Radar, "checkers": sysimg.Checkers, "cronos": sysimg.Cronos,
		"crown": sysimg.Crown, "athena": sysimg.Athena, "rook": sysimg.Rook,
	} {
		if got := wantMode(layout); got != "permissive" {
			t.Errorf("%s wants %s", name, got)
		}
	}
	p, err := profile.For("donut_puffin")
	if err != nil {
		t.Fatal(err)
	}
	if got := wantMode(p.System); got != "enforcing" {
		t.Errorf("donut wants %s", got)
	}
}
