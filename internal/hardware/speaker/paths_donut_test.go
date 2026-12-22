//go:build board_donut

package speaker

import "testing"

func TestDonutMutesTheAmplifierExceptWhenOn(t *testing.T) {
	seqs := sequencesFor(nil)
	for which, seq := range map[string][]kctl{
		"init":      seqs.init,
		"off":       seqs.off,
		"close":     seqs.close,
		"headphone": seqs.path[OutputHeadphone],
	} {
		if last := seq[len(seq)-1]; last.name != ampVolume || last.level != 0 {
			t.Errorf("the %s sequence ends on %+v, want %q at 0", which, last, ampVolume)
		}
	}
	if last := seqs.on[len(seqs.on)-1]; last.name != ampVolume || last.level != ampVolumeFull {
		t.Errorf("the on sequence ends on %+v, want %q at %d", last, ampVolume, ampVolumeFull)
	}
}
