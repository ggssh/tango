// Package summaryok has calls that the summaries of functions accept
// (issue #88): a pointer lent to a call that only reads it and does not
// keep it, a return of &x, and results that are places of a parameter or
// new memory.
package summaryok

type Node struct {
	Val  int
	Next *Node
}

type List struct {
	head *Node
	size int
}

type Box struct {
	items []int
	n     int
}

type Wrap struct {
	b Box
	k int
}

func get(p *Box) int {
	return p.n + len(p.items)
}

// sum reads through its pointer and calls get, which only reads too.
func sum(p *Box) int {
	return get(p) + p.n
}

func (b *Box) Len() int {
	return len(b.items)
}

// Lent: &x to a function that only reads it and does not keep it.
func Lent() int {
	x := Box{items: []int{1, 2}, n: 3}
	r := sum(&x)
	x.n = 4
	return r + x.n
}

// LentField: the address of a field of a local.
func LentField() int {
	w := Wrap{b: Box{n: 2}}
	return get(&w.b) + w.k
}

// ValueRecv: a method with a pointer receiver on a value that it only
// reads.
func ValueRecv() int {
	var b Box
	b.items = []int{1, 2, 3}
	return b.Len()
}

// FieldRecv: the same on a field of a value.
func FieldRecv(w Wrap) int {
	return w.b.Len()
}

// NewBox returns &x: a move of the local x.
func NewBox(n int) *Box {
	b := Box{n: n}
	b.items = append(b.items, n)
	return &b
}

// UseNew writes through the new pointer.
func UseNew() int {
	p := NewBox(2)
	p.n = 5
	return p.n
}

// Front returns a place of the parameter.
func (l *List) Front() *Node {
	return l.head
}

// Second returns a place of the parameter that a step from the head finds.
func (l *List) Second() *Node {
	n := l.head
	if n == nil {
		return nil
	}
	n = n.Next
	return n
}

// Ends reads through the places: a function that does not write can.
func Ends(l *List) int {
	f := l.Front()
	e := l.Second()
	if f == nil || e == nil {
		return 0
	}
	return f.Val + e.Val
}

// Tail returns a part of a parameter.
func Tail(a []int) []int {
	return a[1:]
}

// Same returns a parameter.
func Same(m map[string]int) map[string]int {
	return m
}

// SumTail reads the result.
func SumTail(a []int) int {
	t := Tail(a)
	s := 0
	for _, v := range t {
		s += v
	}
	return s
}

func makeBox() (Box, error) {
	return Box{items: []int{1}}, nil
}

// NewResult writes through a struct that a call gives as new memory.
func NewResult() int {
	b, err := makeBox()
	if err != nil {
		return 0
	}
	b.items[0] = 2
	return b.items[0]
}

func count(b Box) int {
	return len(b.items)
}

// CopyToCall gives a copy of b to a call that does not keep it, then
// writes through b.
func CopyToCall() int {
	b := Box{items: []int{1}}
	n := count(b)
	b.items[0] = 7
	return n + b.items[0]
}
