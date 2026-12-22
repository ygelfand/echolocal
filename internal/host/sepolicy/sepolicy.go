package sepolicy

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
)

const (
	magic = 0xf97cff8c
	ident = "SE Linux"

	// An ebitmap node carries this many bits; the kernel rejects any other.
	mapSize = 64

	verValidateTrans   = 19
	verPolicyCaps      = 22
	verPermissive      = 23
	verBoundary        = 24
	verObjectDefaults  = 27
	verDefaultType     = 28
	verConstraintNames = 29

	// The one constraint expression that carries operands after its header.
	cexprNames = 5

	maxTypes = 1 << 20
)

// Permissive lets the named types do anything, with the rest of the policy still enforced.
func Permissive(policy []byte, names ...string) ([]byte, error) {
	return setPermissive(policy, true, names)
}

// Enforced undoes Permissive.
func Enforced(policy []byte, names ...string) ([]byte, error) {
	return setPermissive(policy, false, names)
}

// IsPermissive reports whether the policy lets the type do anything.
func IsPermissive(policy []byte, name string) (bool, error) {
	found, err := scan(policy, map[string]bool{name: true})
	if err != nil {
		return false, err
	}
	value, ok := found.types[name]
	return ok && found.bits[value], nil
}

func setPermissive(policy []byte, permissive bool, names []string) ([]byte, error) {
	want := make(map[string]bool, len(names))
	for _, name := range names {
		want[name] = true
	}

	found, err := scan(policy, want)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		value, ok := found.types[name]
		if !ok {
			return nil, fmt.Errorf("the policy declares no type named %q", name)
		}
		found.bits[value] = permissive
	}

	out := slices.Concat(policy[:found.at], ebitmap(found.bits), policy[found.end:])

	again, err := scan(out, want)
	if err != nil {
		return nil, fmt.Errorf("the patched policy does not read back: %w", err)
	}
	for _, name := range names {
		if value, ok := again.types[name]; !ok || again.bits[value] != permissive {
			return nil, fmt.Errorf("%q has permissive=%t in the patched policy", name, !permissive)
		}
	}
	return out, nil
}

type found struct {
	at, end int
	bits    map[uint32]bool
	types   map[string]uint32

	vers, config uint32
	classes      map[string]class
	typesEnd     int
}

type class struct {
	value uint32
	perms map[string]uint32
}

// The type table is the fourth of eight symbol tables in a serial stream.
func scan(policy []byte, want map[string]bool) (*found, error) {
	c := &cursor{b: policy}

	if c.u32() != magic {
		return nil, errors.New("not an selinux policy")
	}
	if name := c.bytes(c.u32()); string(name) != ident {
		return nil, fmt.Errorf("policy identifier is %q, want %q", name, ident)
	}

	vers := c.u32()
	config := c.u32()
	syms := c.u32()
	c.u32() // ocons
	if c.err != nil {
		return nil, c.err
	}
	if vers < verPermissive {
		return nil, fmt.Errorf("policy version %d has no permissive map", vers)
	}
	if syms < 4 {
		return nil, fmt.Errorf("policy declares %d symbol tables, want at least 4", syms)
	}

	if vers >= verPolicyCaps {
		c.ebitmap()
	}

	out := &found{
		at:      c.at,
		types:   map[string]uint32{},
		vers:    vers,
		config:  config,
		classes: map[string]class{},
	}
	out.bits = c.ebitmap()
	out.end = c.at

	c.u32() // commons
	c.each(c.u32(), c.common)

	c.u32() // classes
	c.each(c.u32(), func() {
		name, class := c.class(vers)
		out.classes[string(name)] = class
	})

	c.u32() // roles
	c.each(c.u32(), func() { c.role(vers) })

	types := c.u32()
	if c.err != nil {
		return nil, c.err
	}
	if types == 0 || types > maxTypes {
		return nil, fmt.Errorf("policy declares %d types", types)
	}

	c.each(c.u32(), func() {
		name, value := c.typ(vers)
		if value == 0 || value > types {
			c.err = fmt.Errorf("type %q has value %d, outside 1..%d", name, value, types)
			return
		}
		if want[string(name)] {
			out.types[string(name)] = value
		}
	})
	if c.err != nil {
		return nil, c.err
	}
	out.typesEnd = c.at
	return out, nil
}

func ebitmap(bits map[uint32]bool) []byte {
	nodes := map[uint32]uint64{}
	var high uint32
	for bit, set := range bits {
		if !set {
			continue
		}
		nodes[bit/mapSize*mapSize] |= 1 << (bit % mapSize)
		high = max(high, bit/mapSize*mapSize+mapSize)
	}

	out := binary.LittleEndian.AppendUint32(nil, mapSize)
	out = binary.LittleEndian.AppendUint32(out, high)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(nodes)))
	for _, start := range slices.Sorted(maps.Keys(nodes)) {
		out = binary.LittleEndian.AppendUint32(out, start)
		out = binary.LittleEndian.AppendUint64(out, nodes[start])
	}
	return out
}

type cursor struct {
	b   []byte
	at  int
	err error
}

func (c *cursor) u32() uint32 {
	if c.err != nil {
		return 0
	}
	if c.at+4 > len(c.b) {
		c.err = io.ErrUnexpectedEOF
		return 0
	}
	v := binary.LittleEndian.Uint32(c.b[c.at:])
	c.at += 4
	return v
}

func (c *cursor) bytes(n uint32) []byte {
	if c.err != nil {
		return nil
	}
	if uint64(n) > uint64(len(c.b)-c.at) {
		c.err = io.ErrUnexpectedEOF
		return nil
	}
	b := c.b[c.at : c.at+int(n)]
	c.at += int(n)
	return b
}

func (c *cursor) skip(n uint32) { c.bytes(n) }

func (c *cursor) each(n uint32, f func()) {
	for i := uint32(0); i < n && c.err == nil; i++ {
		f()
	}
}

func (c *cursor) ebitmap() map[uint32]bool {
	c.u32() // mapsize
	c.u32() // highbit
	bits := map[uint32]bool{}
	c.each(c.u32(), func() {
		start := c.u32()
		node := binary.LittleEndian.Uint64(c.bytes(8))
		for i := range uint32(mapSize) {
			if node&(1<<i) != 0 {
				bits[start+i] = true
			}
		}
	})
	return bits
}

func (c *cursor) perm() ([]byte, uint32) {
	n := c.u32()
	value := c.u32()
	return c.bytes(n), value
}

func (c *cursor) common() {
	n := c.u32()
	c.u32() // value
	c.u32() // nprim
	nel := c.u32()
	c.skip(n)
	c.each(nel, func() { c.perm() })
}

func (c *cursor) class(vers uint32) ([]byte, class) {
	n := c.u32()
	common := c.u32()
	out := class{value: c.u32(), perms: map[string]uint32{}}
	c.u32() // nprim
	nel := c.u32()
	cons := c.u32()
	name := c.bytes(n)
	c.skip(common)
	c.each(nel, func() {
		perm, value := c.perm()
		out.perms[string(perm)] = value
	})

	c.constraints(vers, cons)
	if vers >= verValidateTrans {
		c.constraints(vers, c.u32())
	}
	if vers >= verObjectDefaults {
		c.skip(12) // default user, role and range
	}
	if vers >= verDefaultType {
		c.skip(4)
	}
	return name, out
}

func (c *cursor) constraints(vers, n uint32) {
	c.each(n, func() {
		c.u32() // permissions
		c.each(c.u32(), func() {
			kind := c.u32()
			c.u32() // attr
			c.u32() // op
			if kind != cexprNames {
				return
			}
			c.ebitmap()
			if vers >= verConstraintNames {
				c.ebitmap() // types
				c.ebitmap() // negative set
				c.u32()     // flags
			}
		})
	})
}

func (c *cursor) role(vers uint32) {
	n := c.u32()
	c.u32() // value
	if vers >= verBoundary {
		c.u32() // bounds
	}
	c.skip(n)
	c.ebitmap() // dominates
	c.ebitmap() // types
}

func (c *cursor) typ(vers uint32) ([]byte, uint32) {
	n := c.u32()
	value := c.u32()
	if vers >= verBoundary {
		c.u32() // properties
		c.u32() // bounds
	} else {
		c.u32() // primary
	}
	return c.bytes(n), value
}
