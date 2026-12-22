package sepolicy

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

const (
	configMLS = 1

	avtabAllowed   = 1
	avtabXperms    = 0x0700
	avtabKeySize   = 8
	avtabDatumSize = 4
	xpermsSize     = 2 + 8*4
)

// Rule allows a process of type Source the named permissions on a Class object of type Target.
type Rule struct {
	Source, Target, Class string
	Perms                 []string
}

func (r Rule) String() string {
	return fmt.Sprintf("allow %s %s:%s %v", r.Source, r.Target, r.Class, r.Perms)
}

// Allow adds a rule to a policy. One the policy already has leaves it unchanged.
func Allow(policy []byte, rule Rule) ([]byte, error) {
	f, err := findRule(policy, rule)
	if err != nil {
		return nil, err
	}

	out := slices.Clone(policy)
	switch {
	case f.datum != 0:
		had := binary.LittleEndian.Uint32(policy[f.datum:])
		binary.LittleEndian.PutUint32(out[f.datum:], had|f.perms)
	default:
		row := make([]byte, 0, avtabKeySize+avtabDatumSize)
		row = binary.LittleEndian.AppendUint16(row, uint16(f.source))
		row = binary.LittleEndian.AppendUint16(row, uint16(f.target))
		row = binary.LittleEndian.AppendUint16(row, uint16(f.class))
		row = binary.LittleEndian.AppendUint16(row, avtabAllowed)
		row = binary.LittleEndian.AppendUint32(row, f.perms)
		binary.LittleEndian.PutUint32(out[f.count:], f.rules+1)
		out = slices.Insert(out, f.end, row...)
	}

	if ok, err := Allows(out, rule); err != nil {
		return nil, fmt.Errorf("the patched policy does not read back: %w", err)
	} else if !ok {
		return nil, fmt.Errorf("the patched policy lacks %q", rule)
	}
	return out, nil
}

// Allows reports whether the policy has the rule for these very types. One granted through an attribute doesn't count.
func Allows(policy []byte, rule Rule) (bool, error) {
	f, err := findRule(policy, rule)
	if err != nil {
		return false, err
	}
	return f.datum != 0 && binary.LittleEndian.Uint32(policy[f.datum:])&f.perms == f.perms, nil
}

type ruleAt struct {
	source, target, class, perms uint32

	// count is where the number of rules is, and end is where the last one stops.
	count, end int
	rules      uint32

	// datum is where the permissions of an existing rule are, or 0.
	datum int
}

func findRule(policy []byte, rule Rule) (*ruleAt, error) {
	h, err := scan(policy, map[string]bool{rule.Source: true, rule.Target: true})
	if err != nil {
		return nil, err
	}
	if h.vers < verBoundary || h.config&configMLS == 0 {
		return nil, fmt.Errorf(
			"policy version %d, config %#x is not one rules can be added to",
			h.vers,
			h.config,
		)
	}

	f := &ruleAt{}
	for name, value := range map[string]*uint32{rule.Source: &f.source, rule.Target: &f.target} {
		v, ok := h.types[name]
		if !ok {
			return nil, fmt.Errorf("the policy declares no type named %q", name)
		}
		*value = v
	}
	class, ok := h.classes[rule.Class]
	if !ok {
		return nil, fmt.Errorf("the policy declares no class named %q", rule.Class)
	}
	f.class = class.value
	for _, name := range rule.Perms {
		value, ok := class.perms[name]
		if !ok || value == 0 || value > 32 {
			return nil, fmt.Errorf("class %q has no permission named %q", rule.Class, name)
		}
		f.perms |= 1 << (value - 1)
	}
	if f.perms == 0 {
		return nil, errors.New("the rule names no permission")
	}

	c := &cursor{b: policy, at: h.typesEnd}
	for _, symbol := range []func(){c.user, c.boolean, c.level, c.category} {
		c.u32() // nprim
		c.each(c.u32(), symbol)
	}

	f.count = c.at
	f.rules = c.u32()
	c.each(f.rules, func() {
		source, target := c.u16(), c.u16()
		class, kind := c.u16(), c.u16()
		if kind&avtabXperms != 0 {
			c.skip(xpermsSize)
			return
		}
		at := c.at
		c.skip(avtabDatumSize)
		if kind&avtabAllowed != 0 && source == f.source && target == f.target && class == f.class {
			f.datum = at
		}
	})
	if c.err != nil {
		return nil, c.err
	}
	f.end = c.at
	return f, nil
}

func (c *cursor) u16() uint32 {
	b := c.bytes(2)
	if b == nil {
		return 0
	}
	return uint32(binary.LittleEndian.Uint16(b))
}

func (c *cursor) user() {
	n := c.u32()
	c.u32() // value
	c.u32() // bounds
	c.skip(n)
	c.ebitmap() // roles

	levels := c.u32()
	if levels != 1 && levels != 2 {
		c.fail(fmt.Errorf("a user's range has %d levels", levels))
		return
	}
	c.skip(levels * 4) // sensitivities
	c.each(levels, func() { c.ebitmap() })

	c.u32() // default sensitivity
	c.ebitmap()
}

func (c *cursor) boolean() {
	c.u32() // value
	c.u32() // state
	c.skip(c.u32())
}

func (c *cursor) level() {
	n := c.u32()
	c.u32() // alias
	c.skip(n)
	c.u32() // sensitivity
	c.ebitmap()
}

func (c *cursor) category() {
	n := c.u32()
	c.u32() // value
	c.u32() // alias
	c.skip(n)
}

func (c *cursor) fail(err error) {
	if c.err == nil {
		c.err = err
	}
}
