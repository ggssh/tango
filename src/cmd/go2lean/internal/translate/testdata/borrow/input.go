// Package borrow has a place as the argument of a call that writes it
// (issue #85): a field, an element, a part of a slice and &x.
package borrow

import "sort"

type Config struct {
	N    int
	Name string
}

type Box struct {
	items []int
	conf  Config
}

type Grid struct {
	rows [][]int
	box  *Box
}

func fill(a []int, v int) {
	for i := range a {
		a[i] = v
	}
}

func set(c *Config, n int) {
	c.N = n
}

func (c *Config) Bump() {
	c.N++
}

// Field: a slice field as the argument, behind a pointer and in a local.
func Field(p *Box) int {
	fill(p.items, 7)
	b := Box{items: []int{1, 2}}
	fill(b.items, 3)
	return b.items[0]
}

// Element: an element of a slice of slices.
func Element(g *Grid, i int) {
	fill(g.rows[i], 1)
}

// Part: a part of a slice, with a call of the package and of sort.
func Part(a []int, k int) {
	fill(a[1:k], 0)
	sort.Ints(a[:k])
}

// Addr: the address of a variable, and of a field behind a pointer.
func Addr(g *Grid) int {
	var c Config
	set(&c, 3)
	set(&g.box.conf, 4)
	return c.N
}

// Recv: a method with a pointer receiver on a value: Go takes the address.
func Recv() int {
	var b Box
	b.conf.Bump()
	b.conf.Bump()
	return b.conf.N
}

// Two: two places that do not overlap in one call.
func two(a, b []int) {
	a[0], b[0] = b[0], a[0]
}

func Two(b *Box, g *Grid) {
	two(b.items, g.rows[0])
}

// Ret: a call with a result and a place.
func count(a []int) int {
	a[0] = 1
	return len(a)
}

func Ret(b *Box) int {
	n := count(b.items[2:])
	return n
}
