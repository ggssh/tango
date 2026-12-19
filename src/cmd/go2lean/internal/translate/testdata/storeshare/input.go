// Package storeshare has stores of values that share memory with another
// place into places that the checks of locals do not follow: a field, an
// element, a map, an append, a parameter. In Go both places see a write
// through one of them, and the model has two copies (issue #104).
package storeshare

type N struct{ x int }

type S struct{ items []int }

type T struct {
	items []int
	m     map[int]int
	p     *N
	s     S
	rows  [][]int
	ps    []*N
	ss    map[int]S
}

// Field: a slice of a field into a field.
func Field(u, t *T) int {
	u.items = t.items
	t.items[0] = 1
	return u.items[0]
}

// Map: a map of a field into a field.
func Map(u, t *T) int {
	u.m = t.m
	t.m[0] = 1
	return u.m[0]
}

// Elem: a slice of a field into an element.
func Elem(u, t *T) int {
	u.rows[0] = t.items
	t.items[0] = 1
	return u.rows[0][0]
}

// Param: a slice of a field into a parameter.
func Param(a []int, t *T) int {
	a = t.items
	t.items[0] = 1
	return a[0]
}

// Append: a slice of a field into an append.
func Append(t *T) int {
	var rows [][]int
	rows = append(rows, t.items)
	t.items[0] = 1
	return rows[0][0]
}

// AppendNew: a new slice into an append, then a write through its first
// name.
func AppendNew() int {
	var rows [][]int
	a := make([]int, 1)
	rows = append(rows, a)
	a[0] = 1
	return rows[0][0]
}

// Struct: a struct with a slice in it, from a field into a field.
func Struct(u, t *T) int {
	u.s = t.s
	t.s.items[0] = 1
	return u.s.items[0]
}

// Local: a slice of a field into a field of a local.
func Local(t *T) int {
	var s S
	s.items = t.items
	t.items[0] = 1
	return s.items[0]
}

// Literal: a slice of a field in a literal that is stored.
func Literal(u, t *T) int {
	u.s = S{items: t.items}
	t.items[0] = 1
	return u.s.items[0]
}

// MapValue: a struct with a slice in it, into a map.
func MapValue(t *T) int {
	m := map[int]S{}
	m[0] = t.s
	t.s.items[0] = 1
	return m[0].items[0]
}

// Pointer: a pointer of a field into an append.
func Pointer(t *T) int {
	var ps []*N
	ps = append(ps, t.p)
	t.p.x = 1
	return ps[0].x
}

// NewStruct: a new struct with a slice in it into a field, with the local
// used after.
func NewStruct(u *T) int {
	c := S{items: make([]int, 1)}
	u.s = c
	u.s.items[0] = 2
	return c.items[0]
}

// NewPointer: a new pointer into a field, with the local used after.
func NewPointer(u *T) int {
	p := &N{}
	u.p = p
	p.x = 1
	return u.p.x
}

// CopyPointer: a copy of a new pointer, with the first name used after.
func CopyPointer() int {
	p := &N{}
	q := p
	p.x = 1
	return q.x
}

func items(t *T) []int { return t.items }

// Call: the result of a call that shares memory with its argument.
func Call(u, t *T) int {
	u.items = items(t)
	t.items[0] = 1
	return u.items[0]
}

func wrap(t *T) S {
	var s S
	s.items = t.items
	return s
}

// Wrapped: the result of a call that stores a slice of its argument in a
// field of a local that it returns.
func Wrapped(t *T) int {
	s := wrap(t)
	t.items[0] = 1
	return s.items[0]
}

func collect(t *T) [][]int {
	var rows [][]int
	rows = append(rows, t.items)
	return rows
}

// Collected: the result of a call that appends a slice of its argument.
func Collected(t *T) int {
	rows := collect(t)
	t.items[0] = 1
	return rows[0][0]
}
