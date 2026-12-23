package dhcp

import (
	"testing"

	"github.com/ygelfand/echolocal/internal/board"
)

func TestOnlyADHCPClientThatSurvivesIsToldTheHostname(t *testing.T) {
	for _, c := range []struct {
		board board.Board
		want  bool
	}{
		{board.Biscuit, true},
		{board.Radar, true},
		{board.Donut, false},
		{board.Checkers, false},
	} {
		if got := tellsDHCP(c.board); got != c.want {
			t.Errorf("%s: tellsDHCP = %v, want %v", c.board.Codename, got, c.want)
		}
	}
}
