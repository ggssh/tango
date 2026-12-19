// Package localcopy has writes through a slice, a map, a pointer or a buffer
// in a copy of a struct value, which the translator rejects because the model
// and Go differ (issue #98).
package localcopy

import (
	"bytes"
	"strings"
)

type Box struct {
	items []int
	m     map[string]int
	p     *int
	n     int
}

type Log struct {
	buf bytes.Buffer
	sb  strings.Builder
	n   int
}

// Deref: t is a copy of *p, and Go writes p.items[0].
func Deref(p *Box) {
	t := *p
	t.items[0] = 1
}

// Elem: t is a copy of ss[i].
func Elem(ss []Box, i int) {
	t := ss[i]
	t.m["a"] = 1
}

// Range: s is a copy of each element of ss.
func Range(ss []Box) {
	for _, s := range ss {
		*s.p = 1
	}
}

// Copy: b and a share their slice, so the result is 1 in Go.
func Copy() int {
	a := Box{items: make([]int, 1)}
	b := a
	b.items[0] = 1
	return a.items[0]
}

// Moved: a is not used after the copy, but it is a copy of *p.
func Moved(p *Box) {
	a := *p
	b := a
	b.items[0] = 1
}

// Kept: the element of ss shares its slice with t.
func Kept() []Box {
	t := Box{items: make([]int, 1)}
	ss := []Box{t}
	t.items[0] = 1
	return ss
}

// Appended: the same with append, in a loop.
func Appended(n int) []Box {
	var ss []Box
	t := Box{items: make([]int, 1)}
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		t.items[0] = i
		ss = append(ss, t)
	}
	return ss
}

// Result: the result of a call can share memory with its arguments.
func Result(ss []Box) {
	t := first(ss)
	t.items[0] = 1
}

func first(ss []Box) Box {
	return ss[0]
}

type Pair struct {
	b Box
	n int
}

// Field: a field of a struct literal that is a copy of a place.
func Field(p *Box) {
	t := Pair{b: *p}
	t.b.items[0] = 1
}

// Filled: a call that writes a slice of a copy.
func Filled(p *Box) {
	t := *p
	fill(t.items)
}

func fill(a []int) {
	if len(a) > 0 {
		a[0] = 1
	}
}

// Reset: a bytes.Buffer value in a struct value parameter shares its bytes
// with the caller's buffer.
func Reset(l Log, s string) {
	l.buf.Reset()
	l.buf.WriteString(s)
}

// Builder: a strings.Builder value in a copy.
func Builder(p *Log, s string) {
	l := *p
	l.sb.WriteString(s)
}

// Buffer: a bytes.Buffer value in a copy.
func Buffer(ls []Log, s string) {
	for _, l := range ls {
		l.buf.WriteString(s)
	}
}

type List struct {
	size int
}

type Iter struct {
	list  *List
	index int
}

func (l *List) Begin() Iter {
	return Iter{list: l}
}

// Clear writes the list, past the memory of the iterator.
func (it *Iter) Clear() {
	it.list.size = 0
}

// ClearAll: it is the result of a call, and Clear writes through it.
func ClearAll(l *List) {
	it := l.Begin()
	it.Clear()
}
