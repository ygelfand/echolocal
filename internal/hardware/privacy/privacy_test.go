package privacy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
)

func TestAthenaHassmicReadsTheLatchAndRequiresThePhysicalButton(t *testing.T) {
	previous := component.Board()
	component.Default().Use(board.Athena)
	t.Cleanup(func() { component.Default().Use(previous) })
	t.Setenv("ECHOLOCAL_MIC_BACKEND", "hassmic")

	line, err := Microphone()
	if err != nil {
		t.Fatal(err)
	}
	g := line.(gating)
	if g.sw != nil {
		t.Fatal("hassmic can grab switch events, so the latch must be read directly")
	}
	g.dir = t.TempDir()
	state := filepath.Join(g.dir, "state")
	if err := os.WriteFile(state, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := g.Set(false); err == nil {
		t.Fatal("software accepted release of the physical mute")
	}
	if muted, err := g.Get(); err != nil || !muted {
		t.Fatalf("hardware mute = %v, %v, want muted", muted, err)
	}

	if err := os.WriteFile(state, []byte("0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if muted, err := g.Get(); err != nil || muted {
		t.Fatalf("hardware mute = %v, %v after the button press, want open", muted, err)
	}
}
