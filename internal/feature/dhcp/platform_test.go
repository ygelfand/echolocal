package dhcp

import (
	"testing"

	"github.com/ygelfand/echolocal/internal/board"
)

func TestOnlyADHCPClientThatSurvivesIsToldTheHostname(t *testing.T) {
	for _, c := range []struct {
		board board.Board
		sdk   string
		want  bool
	}{
		{board.Biscuit, "25", true},
		{board.Biscuit, "22", false},
		{board.Radar, "25", true},
		{board.Donut, "25", false},
		{board.Checkers, "25", false},
	} {
		if got := tellsDHCP(c.board, c.sdk); got != c.want {
			t.Errorf("%s on SDK %s: tellsDHCP = %v, want %v", c.board.Codename, c.sdk, got, c.want)
		}
	}
}
