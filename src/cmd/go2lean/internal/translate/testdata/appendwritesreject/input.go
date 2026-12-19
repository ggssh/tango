package appendwritesreject

import (
	"slices"
	"sync"
)

// Box keeps a slice.
type Box struct {
	s []int
}

// Nil returns something other than p after it appends to p: not an append
// function, so the append to the parameter is an error.
func Nil(p []int, ok bool) []int {
	p = append(p, 1)
	if !ok {
		return nil
	}
	return p
}

// Elem writes p[0]: p is a parameter that the function writes, not an
// append function.
func Elem(p []int) []int {
	p = append(p, 1)
	p[0] = 2
	return p
}

// Copy keeps a second name for the memory of p, and appends to it after
// the append to p: in Go the two appends can write the same element.
func Copy(p []int) []int {
	q := p
	p = append(p, 1)
	q = append(q, 2)
	return p
}

// Keep stores p before it appends: in Go the box and the result can share
// memory.
func Keep(b *Box, p []int) []int {
	b.s = p
	p = append(p, 1)
	return p
}

// Closure: a function literal reads p, and the function changes p after
// the literal is made.
func Closure(p []int) []int {
	n := func() int { return len(p) }
	p = append(p, 1)
	return append(p, n())
}

// Lit appends to p in a function literal.
func Lit(p []int) []int {
	add := func() { p = append(p, 1) }
	add()
	return p
}

// Delete: slices.Delete moves the elements in the memory of the caller's
// slice, so it is not one of the writes of an append function.
func Delete(p []int) []int {
	p = append(p, 1)
	p = slices.Delete(p, 0, 1)
	return p
}

// Other keeps another name for its slice after the call: c and b can
// share memory in Go.
func Other() int {
	b := make([]int, 1, 10)
	c := b
	b = Add(b, 1)
	c = append(c, 2)
	return b[1] + c[1]
}

// Add is an append function.
func Add(p []int, x int) []int {
	p = append(p, x)
	return p
}

// Different gives the result to another variable.
func Different() int {
	b := make([]int, 1, 10)
	c := Add(b, 1)
	return len(b) + len(c)
}

// state and statePool: a function literal in the value of a variable of
// the package has no function around it (it was an internal error of the
// check of the append functions).
type state struct {
	buf []byte
}

var statePool = sync.Pool{
	New: func() interface{} { return &state{} },
}
