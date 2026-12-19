// Package sharedcopy has copies that share memory with the place they were
// copied from, and a write to that memory through one name while the other
// is used after it, which the translator rejects because the model and Go
// differ (issue #100).
package sharedcopy

import "sort"

type Box struct {
	items []int
	m     map[string]int
	p     *int
	n     int
}

type Wrap struct {
	box Box
}

// Field: x shares the array of t.items, so the result is 1 in Go.
func Field(t *Box) int {
	x := t.items
	t.items[0] = 1
	return x[0]
}

// Deref: t.items shares the array of p.items.
func Deref(p *Box) int {
	t := *p
	p.items[0] = 1
	return t.items[0]
}

// Elem: t is a copy of ss[i].
func Elem(ss []Box, i int) int {
	t := ss[i]
	ss[i].items[0] = 1
	return t.items[0]
}

// Row: r shares the array of rows[i].
func Row(rows [][]int, i int) int {
	r := rows[i]
	rows[i][0] = 1
	return r[0]
}

// Map: x is the map of t.m.
func Map(t *Box) int {
	x := t.m
	delete(t.m, "a")
	return x["a"]
}

// Pointer: t.p and p.p point to one int.
func Pointer(p *Box) int {
	t := *p
	*p.p = 1
	return *t.p
}

// Range: s is a copy of an element of ss.
func Range(ss []Box) int {
	n := 0
	for _, s := range ss {
		ss[0].items[0] = 1
		n += s.items[0]
	}
	return n
}

// Nested: t is a copy of a field of w.
func Nested(w *Wrap) int {
	t := w.box
	w.box.items[0] = 1
	return t.items[0]
}

// Chain: x is a copy of a field of a copy of *p.
func Chain(p *Box) int {
	t := *p
	x := t.items
	p.items[0] = 1
	return x[0]
}

// Literal: a literal with the slice of t.
func Literal(t *Box) int {
	s := Box{items: t.items}
	t.items[0] = 1
	return s.items[0]
}

// Items gives the slice of b itself.
func (b *Box) Items() []int {
	return b.items
}

// Result: the result of a call can share memory with its arguments.
func Result(t *Box) int {
	x := t.Items()
	t.items[0] = 1
	return x[0]
}

// Reset writes the array of b.items.
func (b *Box) Reset() {
	b.items[0] = 0
}

// Call: a call that writes through t.
func Call(t *Box) int {
	x := t.items
	t.Reset()
	return x[0]
}

// Through: a write through the copy, which the caller sees in t.items.
func Through(t *Box) {
	x := t.items
	x[0] = 1
}

// ThroughMap: a write to the map of t.m.
func ThroughMap(t *Box) {
	x := t.m
	x["a"] = 1
}

// Sort: sort.Ints writes the array of t.items.
func Sort(t *Box) {
	x := t.items
	sort.Ints(x)
}

// ThroughResult: the result of t.Items() is the slice of t.
func ThroughResult(t *Box) {
	x := t.Items()
	x[0] = 1
}

// Local: rows is used after the write through r.
func Local() int {
	rows := [][]int{{1}}
	r := rows[0]
	r[0] = 2
	return rows[0][0]
}
