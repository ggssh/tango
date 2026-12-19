package moveok

// Moves and copies that are not written (issue #87): each translates. A
// move: the first name is not used after the copy. A copy that is not
// written: neither name is written while both are live. The checks of
// copies follow the second name after the copy.

type Inner struct{ items []int }

type Box struct {
	items []int
	in    Inner
	m     map[int]int
}

type Node struct {
	Val  int
	Next *Node
}

type List struct{ head *Node }

// MoveLocal: a is not used after b := a.
func MoveLocal(n int) int {
	a := make([]int, 2)
	b := a
	b[0] = n
	return b[0] + len(b)
}

// NotWritten: both names are read, and neither is written.
func NotWritten(n int) int {
	a := []int{n, 2}
	b := a
	return a[0] + b[0]
}

// NotWrittenMap: the same for a map.
func NotWrittenMap(k int) int {
	m := map[int]int{1: 10}
	m2 := m
	return m[k] + len(m2)
}

// MoveMap: a write through the second name of a map that the first name
// does not see after.
func MoveMap(k, v int) int {
	m := map[int]int{}
	m2 := m
	m2[k] = v
	return m2[k]
}

// StoreField: a new slice moves into a field.
func StoreField(b *Box, n int) {
	items := make([]int, n)
	b.items = items
	b.items = append(b.items, 1)
}

// StoreLit: a new slice moves into a literal (R8).
func StoreLit(n int) *Box {
	items := make([]int, n)
	return &Box{items: items}
}

// StoreDeep: a literal in a literal, stored into a field.
func StoreDeep(b *Box, n int) {
	items := make([]int, n)
	b.in = Inner{items: items}
	b.in.items = append(b.in.items, 1)
}

// LocalLit: a new map moves into a local literal that is written.
func LocalLit(k int) int {
	m := map[int]int{}
	b := Box{m: m}
	b.m[k] = 1
	return len(b.m)
}

// Pop: a part of a local in a function that writes a slice (a move).
func Pop(n int) int {
	stack := []int{1, 2, 3}
	stack[0] = n
	stack = stack[:len(stack)-1]
	return len(stack) + stack[0]
}

// Shift: a part of a field stored back into the field.
//
//lean:requires b != nil
func Shift(b *Box) {
	if len(b.items) > 0 {
		b.items[0] = 0
		b.items = b.items[1:]
	}
}

// TrimRow: a part of an element stored back into the element.
func TrimRow(rows [][]int) {
	if len(rows) > 0 && len(rows[0]) > 0 {
		rows[0] = rows[0][:len(rows[0])-1]
	}
}

// AppendMove: the result of append on a slice that is not used after it
// (R7).
func AppendMove(n int) int {
	a := []int{1}
	b := append(a, n)
	b[0] = 5
	return b[0] + b[1]
}

// AppendStore: the same, into a field.
func AppendStore(b *Box, n int) {
	a := make([]int, 0, 4)
	b.items = append(a, n)
}

// AppendAssign: the same, into a variable that exists.
func AppendAssign(n int) int {
	a := []int{1}
	var b []int
	b = append(a, n)
	b[1] = 3
	return b[1]
}

// Grow: a slice that grows and is returned: the caller has the only name.
func Grow(n int) []int {
	s := make([]int, 0, 2)
	s = append(s, n)
	s[0] = n + 1
	return s
}

// GrowPart: a part of a new local that is returned.
func GrowPart(n int) []int {
	s := []int{n, 1, 2}
	s[1] = 0
	return s[:2]
}

// PushFront: the old head moves into the new node.
//
//lean:requires l != nil
func (l *List) PushFront(v int) {
	l.head = &Node{Val: v, Next: l.head}
}

// Reset: a copy of a field whose field then takes a new slice: the copy is
// the only name of the old memory.
//
//lean:requires b != nil
func Reset(b *Box) int {
	old := b.items
	b.items = nil
	if len(old) > 0 {
		old[0] = 1
	}
	return len(old)
}
