// Package paramwrite has two uses of a parameter that the translator rejects,
// because the model and Go differ (issue #96).
package paramwrite

type Box struct {
	items []int
	m     map[string]int
	p     *int
	n     int
}

type Node struct {
	v    int
	next *Node
}

// SetOther: Go writes q.v, and the caller's *p does not change. The model
// would give the caller the value at q.
func SetOther(p *Box, q *Box) {
	p = q
	p.n = 1
}

// SetNew: the second write is to new memory, which the caller does not see.
func SetNew(p *int) {
	*p = 1
	p = new(int)
	*p = 2
}

// SetNil: the caller's pointer is not nil after the call.
func SetNil(b *Box) {
	b.n = 1
	b = nil
}

// Step: a pointer parameter that walks a list.
func Step(p *Node) {
	p.v = 1
	p = p.next
	p.v = 2
}

// NewSlice: the caller keeps its slice, with a[0] = 1.
func NewSlice(a []int) {
	a[0] = 1
	a = make([]int, 3)
	a[0] = 2
}

// NewMap: the caller's map has "a" = 1.
func NewMap(m map[string]int) {
	m["a"] = 1
	m = map[string]int{}
	m["a"] = 2
}

// SetItem: the copy of b shares its slice with the caller's Box.
func SetItem(b Box) {
	b.items[0] = 1
}

// Inc: the same, with ++.
func Inc(b Box) {
	b.items[0]++
}

// SetEntry: a map field.
func SetEntry(b Box) {
	b.m["a"] = 1
}

// Del: delete from a map field.
func Del(b Box) {
	delete(b.m, "a")
}

// SetPtr: a write through a pointer field.
func SetPtr(b Box) {
	*b.p = 1
}

// SetRow: an array of slices.
func SetRow(rows [2][]int) {
	rows[0][0] = 1
}

// Swap: a value receiver.
func (b Box) Swap(i, j int) {
	b.items[i], b.items[j] = b.items[j], b.items[i]
}

// Literal: the parameter of a function literal.
func Literal() func(Box) {
	return func(b Box) {
		b.items[0] = 1
	}
}

// Set: a function literal in a variable of the package.
var Set = func(b Box) {
	b.items[0] = 1
}

// The uses below translate.

// SetN writes only its copy of b.
func SetN(b Box) int {
	b.n = 1
	b.items = nil
	return b.n
}

// Read: a pointer parameter that the function does not write can take
// another value.
func Read(p *Node) int {
	if p.next != nil {
		p = p.next
	}
	return p.v
}

// Fresh: a new variable for the new slice.
func Fresh(a []int) []int {
	a[0] = 1
	b := make([]int, 3)
	b[0] = 2
	return b
}
