// Package storeshareok has stores into fields, elements and appends that
// the translator accepts: the value is new, or no other name for its memory
// is used after the store (issue #104).
package storeshareok

type N struct {
	x    int
	next *N
}

type S struct{ items []int }

type T struct {
	items []int
	b     []byte
	p     *N
	s     S
	rows  [][]int
	ps    []*N
}

// New: new values into a field, an element and an append.
func New(u *T, n int) int {
	u.items = make([]int, n)
	u.s = S{items: []int{1, 2}}
	u.p = &N{x: 1}
	u.rows = append(u.rows, make([]int, 1))
	u.items = append(u.items, 1)
	return len(u.items)
}

// Move: a new local that is not used after the store.
func Move(u *T) {
	p := &N{x: 1}
	p.x = 2
	u.p = p
	row := make([]int, 2)
	row[0] = 1
	u.rows = append(u.rows, row)
}

// Return: a new local that is used after the store only past a return.
func Return(u *T, x int) {
	p := &N{x: x}
	if u.p == nil {
		u.p = p
		return
	}
	u.p.next = p
}

// Swap: the elements of a slice change places.
func Swap(u *T, i, j int) {
	u.rows[i], u.rows[j] = u.rows[j], u.rows[i]
	u.rows[i][0] = 1
}

// Bytes: a conversion makes new memory.
func Bytes(u *T, s string) {
	u.b = []byte(s)
	u.b[0] = 'x'
}

// Walk: the next node of a list into the same place.
func Walk(u *T) {
	if u.p != nil {
		u.p = u.p.next
	}
	u.items = nil
}

// Wrap: a function that writes nothing can put a slice of its argument in
// a value that it returns.
func Wrap(t *T) S {
	var s S
	s.items = t.items
	return s
}
