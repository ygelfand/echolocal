package privacy

import (
	"testing"
	"time"
)

func TestACutUnderWayIsWaitedOut(t *testing.T) {
	const slowest = 1100 * time.Millisecond

	g := gating{dir: t.TempDir()}
	for _, tc := range []struct {
		state string
		cut   bool
		waits bool
	}{
		{state: "0\n"},
		{state: "2\n", waits: true},
		{state: "1\n", cut: true},
	} {
		if err := write(g.state(), tc.state); err != nil {
			t.Fatal(err)
		}
		if cut, err := g.Get(); err != nil || cut != tc.cut {
			t.Errorf("state %q reads as cut %v, %v, want %v", tc.state, cut, err, tc.cut)
		}
		if waits := g.Lag() > slowest; waits != tc.waits {
			t.Errorf("state %q waits %s", tc.state, g.Lag())
		}
	}
}
