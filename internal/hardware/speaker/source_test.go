package speaker

import (
	"math"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/audio/aec"
	"github.com/ygelfand/libcountertop/pkg/audio/mix"

	"github.com/ygelfand/echolocal/internal/config"
)

type recorder struct {
	at   []uint64
	fill int16
}

func (r *recorder) Render(at uint64, out []int16) {
	r.at = append(r.at, at)
	for i := range out {
		out[i] = r.fill
	}
}

func playedAt(t *testing.T, p *Player, from uint64) []int16 {
	t.Helper()

	parts, _, _ := p.engine.Parts(from, period*Channels)
	out := make([]int16, period*Channels)
	p.Render(parts, out)
	return out
}

func played(t *testing.T, p *Player) []int16 { return playedAt(t, p, 0) }

func newTestPlayer() *Player {
	p := &Player{room: aec.NewRing(Rate)}
	p.engine = mix.NewEngine(mix.Format{Rate: Rate, Channels: Channels, Period: period}, p)
	p.SetVolume(VolumeSteps)
	return p
}

func TestNothingAttachedPlaysTheQueueAlone(t *testing.T) {
	p := newTestPlayer()
	p.engine.Push(config.StreamMedia, []int16{100, 200, 300})

	got := played(t, p)

	if got[0] != 100 || got[1] != 200 || got[2] != 300 {
		t.Errorf("queue = %v, want 100 200 300", got[:3])
	}
	if got[3] != 0 {
		t.Errorf("past the queue = %d, want silence", got[3])
	}
}

func TestASourceIsSummedWithTheQueue(t *testing.T) {
	p := newTestPlayer()
	p.engine.Push(config.StreamMedia, []int16{100, 200})
	p.Attach(&recorder{fill: 10})

	got := played(t, p)

	if got[0] != 110 || got[1] != 210 {
		t.Errorf("mixed = %v, want 110 210", got[:2])
	}
	if got[2] != 10 {
		t.Errorf("past the queue = %d, want the source alone", got[2])
	}
}

func TestSummingTwoLoudThingsClampsInsteadOfWrapping(t *testing.T) {
	p := newTestPlayer()
	p.engine.Push(config.StreamMedia, []int16{math.MaxInt16 - 10})
	p.Attach(&recorder{fill: 1000})

	if got := played(t, p)[0]; got != math.MaxInt16 {
		t.Errorf("mixed = %d, want %d", got, math.MaxInt16)
	}
}

func TestTheSourceIsAskedForTheFramesAboutToBePlayed(t *testing.T) {
	p := newTestPlayer()
	rec := &recorder{}
	p.Attach(rec)

	playedAt(t, p, 0)
	playedAt(t, p, period)

	want := []uint64{0, period}
	if len(rec.at) != 2 || rec.at[0] != want[0] || rec.at[1] != want[1] {
		t.Errorf("asked at %v, want %v", rec.at, want)
	}
}

func TestSpeakersInTheRoomAreKeptForTheEchoReference(t *testing.T) {
	p := newTestPlayer()
	out := make([]int16, period*Channels)
	room := make([]int16, period*Channels)
	room[2], room[3] = 400, 200
	p.Played(out, room, 0)

	got := make([]int16, 2)
	if !p.Room(0, got) || got[1] != 300 {
		t.Errorf("the room reads %v, want the speaker's mono 300 at frame 1", got)
	}
	p.Played(out, nil, period)
	if p.Room(period, got) {
		t.Error("with no speaker in the room there is still a room to read")
	}
}

func TestDetachingStopsTheSource(t *testing.T) {
	p := newTestPlayer()
	p.Attach(&recorder{fill: 10})
	p.Attach(nil)

	if got := played(t, p)[0]; got != 0 {
		t.Errorf("detached = %d, want silence", got)
	}
}

func TestTheSourceFollowsTheMediaLevelLive(t *testing.T) {
	p := newTestPlayer()
	p.Attach(&recorder{fill: 10000})
	p.engine.Push(config.StreamVoice, []int16{1000})

	p.SetLevel(config.StreamMedia, 60)
	p.SetLevel(config.StreamVoice, 100)
	got := played(t, p)

	want := int16(float32(10000)*gainFor(p.Output(), 0.6) + 1000)
	if got[0] != want {
		t.Errorf("mixed = %d, want media at its level plus voice at full, %d", got[0], want)
	}

	p.Mute(config.StreamMedia, false)
	p.SetVolume(VolumeSteps / 2)
	p.SetLevel(config.StreamMedia, 100)
	half := played(t, p)[2]
	p.SetVolume(VolumeSteps)
	p.SetLevel(config.StreamMedia, 50)
	if again := played(t, p)[2]; again != half {
		t.Errorf(
			"main 50 level 100 played %d, main 100 level 50 played %d, want the same",
			half,
			again,
		)
	}

	p.Mute(config.StreamMedia, true)
	if got := played(t, p)[0]; got != 0 {
		t.Errorf("muted media still played %d", got)
	}
}
