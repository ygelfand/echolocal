package sepolicy

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"testing"
)

type avRule struct{ source, target, class, kind, perms uint32 }

// ruled is the stand-in policy with everything between the type table and the end of the rules.
func ruled(rules []avRule, tail string) []byte {
	w := &builder{b: policy([]uint32{1}, types, "")}

	w.u32(1, 1) // users
	w.u32(1, 1, 0)
	w.key("u")
	w.bitmap(0)
	w.u32(2, 1, 1) // a range of two levels
	w.bitmap()
	w.bitmap(0, 1023)
	w.u32(1)
	w.bitmap()

	w.u32(1, 1) // booleans
	w.u32(1, 0, 4)
	w.key("flag")

	w.u32(1, 1) // sensitivities
	w.u32(2, 0)
	w.key("s0")
	w.u32(1)
	w.bitmap(0)

	w.u32(1, 1) // categories
	w.u32(2, 1, 0)
	w.key("c0")

	w.u32(uint32(len(rules)))
	for _, r := range rules {
		for _, v := range []uint32{r.source, r.target, r.class, r.kind} {
			w.b = binary.LittleEndian.AppendUint16(w.b, uint16(v))
		}
		if r.kind&avtabXperms != 0 {
			w.b = append(w.b, make([]byte, xpermsSize)...)
			continue
		}
		w.u32(r.perms)
	}
	w.key(tail)
	return w.b
}

var (
	readSu = Rule{Source: "init", Target: "su", Class: "file", Perms: []string{"read"}}

	others = []avRule{
		{source: 2, target: 1, class: 1, kind: avtabAllowed, perms: 1},
		{source: 3, target: 1, class: 1, kind: 0x0100},
		{source: 3, target: 1, class: 1, kind: 2, perms: 1},
	}
)

func TestAllowAddsOneRule(t *testing.T) {
	in := ruled(others, "tail")
	if had, err := Allows(in, readSu); err != nil || had {
		t.Fatalf("Allows before = %t, %v", had, err)
	}

	out, err := Allow(in, readSu)
	if err != nil {
		t.Fatalf("Allow: %v", err)
	}
	want := ruled(append(slices.Clone(others), avRule{3, 1, 1, avtabAllowed, 1}), "tail")
	if !bytes.Equal(out, want) {
		t.Errorf("policy is not the old one plus the rule:\n%x\n%x", out, want)
	}

	again, err := Allow(out, readSu)
	if err != nil || !bytes.Equal(again, out) {
		t.Errorf("adding it twice changed the policy, err=%v", err)
	}
}

func TestAllowWidensARule(t *testing.T) {
	out, err := Allow(ruled([]avRule{{3, 1, 1, avtabAllowed, 4}}, "tail"), readSu)
	if err != nil {
		t.Fatalf("Allow: %v", err)
	}
	if want := ruled([]avRule{{3, 1, 1, avtabAllowed, 5}}, "tail"); !bytes.Equal(out, want) {
		t.Errorf("got\n%x want\n%x", out, want)
	}
}

func TestAllowErrors(t *testing.T) {
	good := ruled(others, "tail")
	for name, tc := range map[string]struct {
		policy []byte
		rule   Rule
		want   string
	}{
		"type":  {good, Rule{"init", "nobody", "file", []string{"read"}}, `no type named "nobody"`},
		"class": {good, Rule{"init", "su", "process", []string{"read"}}, `no class named "process"`},
		"perm":  {good, Rule{"init", "su", "file", []string{"fly"}}, `no permission named "fly"`},
		"none":  {good, Rule{"init", "su", "file", nil}, "names no permission"},
		"cut":   {good[:len(good)-20], readSu, "EOF"},
	} {
		if _, err := Allow(
			tc.policy,
			tc.rule,
		); err == nil ||
			!strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}

func TestEnforcedUndoesPermissive(t *testing.T) {
	in := ruled(others, "tail")
	open, err := Permissive(in, "init")
	if err != nil {
		t.Fatal(err)
	}
	if yes, err := IsPermissive(open, "init"); err != nil || !yes {
		t.Fatalf("IsPermissive = %t, %v", yes, err)
	}
	back, err := Enforced(open, "init")
	if err != nil || !bytes.Equal(back, in) {
		t.Errorf("did not come back to the original, err=%v", err)
	}
}
