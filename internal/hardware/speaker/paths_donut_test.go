//go:build board_donut

package speaker

import (
	"testing"

	"github.com/ygelfand/libcountertop/pkg/audio/alsa"
)

func lastWrite(seq []kctl, name string) (kctl, bool) {
	for i := len(seq) - 1; i >= 0; i-- {
		if seq[i].name == name {
			return seq[i], true
		}
	}
	return kctl{}, false
}

func TestDonutMutesTheAmplifierExceptWhenOn(t *testing.T) {
	seqs := sequencesFor(nil)
	for which, seq := range map[string][]kctl{
		"before":    seqs.before,
		"init":      seqs.init,
		"off":       seqs.off,
		"close":     seqs.close,
		"headphone": seqs.path[OutputHeadphone],
	} {
		if k, ok := lastWrite(seq, ampVolume); !ok || k.level != 0 {
			t.Errorf("the %s sequence leaves %q at %+v, want 0", which, ampVolume, k)
		}
	}
	if k, ok := lastWrite(seqs.on, ampVolume); !ok || k.level != ampVolumeFull {
		t.Errorf("the on sequence leaves %q at %+v, want %d", ampVolume, k, ampVolumeFull)
	}
	if k, ok := lastWrite(seqs.on, ampFeed); !ok || k.value != "On" {
		t.Errorf("the on sequence leaves %q at %+v, want On", ampFeed, k)
	}
}

func TestDonutOpensTheJackOnlyForTheHeadphones(t *testing.T) {
	seqs := sequencesFor(nil)
	for which, want := range map[Output]string{OutputSpeaker: "OPEN", OutputHeadphone: "AUDIO_AMP"} {
		if k, ok := lastWrite(seqs.path[which], jackMux); !ok || k.value != want {
			t.Errorf("the %s path leaves %q at %+v, want %s", which, jackMux, k, want)
		}
	}
}

// The kernel refuses to prepare DL1 while nothing it can play to is routed.
func TestDonutRoutesPlaybackBeforeOpeningIt(t *testing.T) {
	seqs := sequencesFor(nil)
	for _, name := range []string{"O03 I05 Switch", "O04 I06 Switch", codecFeed} {
		if k, ok := lastWrite(seqs.before, name); !ok || k.value != "On" {
			t.Errorf("before opening, %q is %+v, want On", name, k)
		}
		for which, seq := range map[string][]kctl{"off": seqs.off, "close": seqs.close} {
			if _, ok := lastWrite(seq, name); ok {
				t.Errorf("the %s sequence changes %q, which reopening needs", which, name)
			}
		}
	}
}

type written map[string]string

func (w written) Find(name string) (alsa.Control, error) { return alsa.Control{Name: name}, nil }
func (w written) SetEnum(name, item string) error        { w[name] = item; return nil }
func (w written) SetInt(name string, _ uint32) error     { w[name] = "set"; return nil }
func (w written) SetBytes(name string, _ []byte) error   { w[name] = "set"; return nil }

// Playback is opened before Run, on a player that has chosen nothing yet.
func TestDonutPreparesAPlayerThatHasNotRun(t *testing.T) {
	got := written{}
	new(Player).prepare(got)
	for _, name := range []string{"O03 I05 Switch", "O04 I06 Switch", codecFeed, ampFeed} {
		if got[name] != "On" {
			t.Errorf("a new player opens playback with %q at %q, want On", name, got[name])
		}
	}
}
