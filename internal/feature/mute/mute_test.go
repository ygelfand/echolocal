package mute

import (
	"sync"
	"testing"
	"time"

	"github.com/ygelfand/echolocal/internal/config"
)

type gated struct {
	mu      sync.Mutex
	cut     bool
	onWrite func()
}

func (g *gated) Get() (bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.cut, nil
}

func (g *gated) flip() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cut = !g.cut
}

func (g *gated) Set(cut bool) error {
	g.mu.Lock()
	g.cut = cut
	g.mu.Unlock()
	g.onWrite()
	return nil
}

func (g *gated) Toggle() (bool, error) { panic("the hardware toggles this one") }
func (*gated) HardwareToggles() bool   { return true }
func (*gated) Lag() time.Duration      { return 60 * time.Millisecond }

type slow struct{ gated }

func (s *slow) Set(bool) error {
	time.AfterFunc(10*time.Millisecond, s.flip)
	return nil
}

func TestARestoredMuteIsReadOnceItHasLanded(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	m := build()
	m.line = &slow{}

	var c config.Config
	c.Microphone.Muted = true
	m.Restore(c)
	if !m.sw.Get() {
		t.Error("the switch says the microphones are live")
	}
}

func TestAReportOfOurOwnMuteChangesNothing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	line := &gated{}
	m := build()
	m.line = line
	m.sw.Set(false)

	var got []bool
	m.Changed.Listen(func(muted bool) { got = append(got, muted) })

	var echo sync.WaitGroup
	line.onWrite = func() {
		echo.Go(m.reported)
		time.Sleep(10 * time.Millisecond)
	}
	m.Set(true)
	echo.Wait()
	if len(got) != 1 || !got[0] {
		t.Fatalf("muting from software reported %v, want one mute", got)
	}

	line.flip()
	m.reported()
	line.flip()
	m.reported()
	if len(got) != 3 || got[1] || !got[2] {
		t.Fatalf("then two button presses reported %v, want an unmute and a mute", got[1:])
	}
}
