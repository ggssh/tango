// Package localcopyok has writes through the slices, maps and pointers of
// local struct values that are new, which the translator accepts (issue #98).
package localcopyok

import "bytes"

type Box struct {
	items []int
	m     map[string]int
	p     *int
	n     int
}

type Log struct {
	buf bytes.Buffer
	n   int
}

// Literal: the slice of t is new.
func Literal() int {
	t := Box{items: make([]int, 2), m: map[string]int{}}
	t.items[0] = 1
	t.m["a"] = 2
	return t.items[0] + t.m["a"]
}

// Zero: a zero value, then new slices.
func Zero() Box {
	var t Box
	t.items = []int{1, 2}
	t.items[1] = 3
	return t
}

// Pointer: a new pointer in a literal.
func Pointer() int {
	t := Box{p: new(int)}
	*t.p = 1
	return *t.p
}

// Fill: a loop that makes new values and appends them after the writes.
func Fill(n int) []Box {
	var ss []Box
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		t := Box{items: make([]int, 1)}
		t.items[0] = i
		ss = append(ss, t)
	}
	return ss
}

// Copy: a copy to the copy only.
func Copy(p *Box) int {
	t := *p
	t.n = 1
	t.items = nil
	return t.n
}

// Write: a buffer in a new struct.
func Write(s string) string {
	var l Log
	l.buf.WriteString(s)
	l.n++
	return l.buf.String()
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

// Next writes only the iterator.
func (it *Iter) Next() bool {
	if it.index < it.list.size {
		it.index++
		return true
	}
	return false
}

// Count: Next writes only the copy that Iter gives.
func Count(l *List) int {
	it := l.Begin()
	n := 0
	ok := it.Next()
	if ok {
		n++
	}
	return n
}
