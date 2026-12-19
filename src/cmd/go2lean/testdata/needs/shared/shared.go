// Package shared has one use for each rule of the design for shared memory
// (docs/design/shared-memory.md). go2lean needs -all counts them by rule.
package shared

import "sort"

type Node struct {
	Val  int
	Next *Node
}

type List struct {
	head *Node
}

type Config struct {
	N int
}

type Box struct {
	items []int
}

// Alias: p is the place x (design 3.2). It translates since step 3
// (issue #86).
func Alias() int {
	x := Config{N: 1}
	p := &x
	p.N = 2
	return x.N
}

// Borrow: a part of a slice as an argument that the call writes (3.3). It
// translates since step 2 (issue #85).
func Borrow(a []int, k int) {
	sort.Ints(a[:k])
}

// Move: a is not used after the copy (3.4).
func Move() []int {
	a := []int{1, 2}
	b := a
	b[0] = 3
	return b
}

// NotWritten: neither a nor b is written (3.4).
func NotWritten() int {
	a := []int{1, 2}
	b := a
	return len(a) + len(b)
}

// Front: the result is a place of the parameter (3.5). It translates
// since step 5 (issue #88): the callers know that the result is a place of l.
func (l *List) Front() *Node {
	return l.head
}

// Walk: p walks the list and writes (3.6).
func (l *List) Walk() {
	for p := l.head; p != nil; p = p.Next {
		p.Val++
	}
}

// Same: p and q are two names for one node, compared at run time (4).
func Same(p, q *Node) bool {
	return p == q
}

// NotShared: a = append(a, b...) shares no memory. It translates (#94).
func NotShared(b []int) []int {
	a := []int{}
	a = append(a, b...)
	return a
}

// Unclassified: two slices of one array, both written.
func Unclassified() {
	a := []int{1, 2}
	b := a
	b[0] = 3
	a[1] = 4
}

func set(c *Config) {
	c.N = 1
}

// BorrowAddr: &x as an argument that the call writes (3.3). It translates
// since step 2 (issue #85).
func BorrowAddr() int {
	var c Config
	set(&c)
	return c.N
}

// AliasPart: b is the place a[1:] (3.2). It translates since step 3
// (issue #86).
func AliasPart(a []int) {
	b := a[1:]
	b[0] = 1
}

// Keep: the function keeps its parameter (3.5).
func Keep(items []int) *Box {
	return &Box{items: items}
}

// Choose: the place of p is not the same on all paths (4).
func Choose(c bool, x, y *Node) {
	p := x
	if c {
		p = y
	}
	p.Val = 1
}

// SetParam: an in-out parameter that takes a new pointer: the translation,
// which would write back only the old one, is missing (issue #96).
func SetParam(c *Config) {
	c.N = 1
	c = &Config{}
	c.N = 2
}

// WriteCopy: a write through a slice of a struct parameter, which the caller
// sees (3.5, issue #96).
func WriteCopy(b Box) {
	b.items[0] = 1
}

// CopyDeref: a write through a slice of a copy of *p, which *p sees: two
// names for one slice that live on (4, issue #98).
func CopyDeref(p *Box) {
	t := *p
	t.items[0] = 1
}

// CopyMoved: a is not used after the copy, so b can take its slice (3.4,
// issue #98).
func CopyMoved() int {
	a := Box{items: make([]int, 1)}
	b := a
	b.items[0] = 1
	return b.items[0]
}

// CopyField: x shares the array of p.items, and x is read after a write
// through p: two names that live on (4, issue #100).
func CopyField(p *Box) int {
	x := p.items
	p.items[0] = 1
	return x[0]
}

// Items gives the slice of b itself.
func (b *Box) Items() []int {
	return b.items
}

// CopyResult: x is the slice of p, which the caller sees after a write
// through x: a fact about Items (3.5, issue #100).
func CopyResult(p *Box) {
	x := p.Items()
	x[0] = 1
}

// StoreField: q.items takes the slice of p.items, and both live on after
// a write through p (4, issue #104).
func StoreField(p, q *Box) {
	q.items = p.items
	p.items[0] = 1
}

// StoreResult: q.items takes the slice of p, which Items gives: a fact
// about Items (3.5, issue #104).
func StoreResult(p, q *Box) {
	q.items = p.Items()
	p.items[0] = 1
}

// RangePart: w is the place a[1:], but a range over it is not a use that
// the alias rule takes yet (3.2, issue #86).
func RangePart(a []int) int {
	w := a[1:]
	w[0] = 1
	s := 0
	for _, v := range w {
		s += v
	}
	return s
}
