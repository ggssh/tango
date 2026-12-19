package movereject

import "bytes"

// Near uses that are not moves or copies that are not written (issue
// #87): each is an error.

type Inner struct{ items []int }

type Outer struct{ in Inner }

type Box struct {
	items []int
	b     []byte
}

// WriteCopyReadFirst: the first name is read after a write through the
// second.
func WriteCopyReadFirst() int {
	a := []int{1, 2}
	b := a
	b[0] = 7
	return a[0]
}

// WriteFirstReadCopy: the other direction.
func WriteFirstReadCopy() int {
	a := []int{1, 2}
	b := a
	a[0] = 7
	return b[0]
}

// MapWrite: the same for a map.
func MapWrite(k int) int {
	m := map[int]int{}
	m2 := m
	m2[k] = 1
	return m[k]
}

// Param: a parameter is not a move: the caller has it.
func Param(a []int) int {
	b := a
	b[0] = 7
	return b[0]
}

// Loop: a copy in each pass of a loop gives the second pass a second name.
func Loop() int {
	a := []int{1}
	var l [][]int
	for range 2 {
		l = append(l, a)
	}
	l[0][0] = 5
	return l[1][0]
}

// EarlyContinue: the return after the store does not end the path: the
// continue leaves the block first.
func EarlyContinue(b *Box, c bool) int {
	e := []int{1}
	for i := range 2 {
		if i == 0 {
			b.items = e
			if c {
				continue
			}
			return 0
		}
	}
	e[0] = 7
	return b.items[0]
}

// Nested: a local in a literal in a literal, read after a write through
// the copy.
func Nested() int {
	a := []int{1, 2}
	w := Outer{in: Inner{items: a}}
	w.in.items[0] = 7
	return a[0]
}

// NestedParam: the same for a parameter.
func NestedParam(a []int) int {
	w := Outer{in: Inner{items: a}}
	w.in.items[0] = 7
	return 0
}

// AppendTwice: two appends on one slice write the same element.
func AppendTwice() int {
	a := make([]int, 1, 4)
	b := append(a, 5)
	c := append(a, 6)
	return b[1] + c[1]
}

// AppendThenGrow: an append on the field writes the element that the result
// of the first append has.
func AppendThenGrow(t *Box) int {
	x := t.items
	b := append(x, 5)
	t.items = append(t.items, 6)
	return b[len(b)-1]
}

// GrowThenWrite: the field still shares memory with the copy after an
// append to it.
func GrowThenWrite(t *Box) int {
	d := t.items
	t.items = append(t.items, 6)
	d[0] = 8
	return len(d)
}

// ParamPart: a part of a parameter that the function writes.
func ParamPart(a []int) {
	a = a[1:]
	a[0] = 1
}

// TrimStore: in Go the result of bytes.TrimSpace shares the memory of its
// argument.
func TrimStore(t *Box, p []byte) {
	x := bytes.TrimSpace(p)
	t.b = x
}

// ReturnParamPart: a part of a parameter goes back to the caller.
func ReturnParamPart(a []int) []int {
	b := a
	b = b[1:]
	a[0] = 1
	return b
}
