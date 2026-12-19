// Package sharedcopyok has copies that share memory with the place they
// were copied from, which the translator accepts because no write to that
// memory is seen through the other name (issue #100).
package sharedcopyok

import "slices"

type Box struct {
	items []int
	n     int
}

// Read: neither name is written.
func Read(t *Box) int {
	x := t.items
	n := 0
	for _, v := range x {
		n += v
	}
	return n
}

// Before: the copy is not used after the write.
func Before(t *Box) int {
	x := t.items
	n := len(x)
	t.items = append(t.items, 1)
	return n
}

// Append: append writes the array of t.items only past the length of x.
func Append(t *Box) int {
	x := t.items
	t.items = append(t.items, 1)
	return len(x) + len(t.items)
}

// Count: a write to a field of *p, which t does not share.
func Count(p *Box) int {
	t := *p
	p.n = 1
	return t.n
}

// Fresh: x takes a new slice before the write.
func Fresh(t *Box) int {
	x := t.items
	x = make([]int, 1)
	x[0] = 1
	return x[0] + len(t.items)
}

// Moved: t.items takes another value, so only x has the array.
func Moved(t *Box) int {
	x := t.items
	t.items = nil
	if len(x) > 0 {
		x[0] = 1
	}
	return len(x)
}

// New: s is new and is not used after the write through x.
func New() int {
	s := Box{items: make([]int, 1)}
	x := s.items
	x[0] = 1
	return x[0]
}

// Clone gives a new slice.
func (b *Box) Clone() []int {
	return slices.Clone(b.items)
}

// Copy: the result of Clone shares no memory with b.
func Copy(t *Box) int {
	x := t.Clone()
	if len(t.items) > 0 {
		t.items[0] = 1
	}
	return len(x)
}

// Branch: the copy and the write are in two branches.
func Branch(t *Box, c bool) int {
	x := make([]int, 1)
	if c {
		x = t.items
	} else {
		x[0] = 1
	}
	return len(x)
}
