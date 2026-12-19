// Package summaries calls functions whose summaries tell what they do with
// a pointer argument, for go2lean issue #88: a constructor that returns the
// address of a local, a method with a pointer receiver called on a value, the
// address of a local lent to a function that only reads it, and a method
// that gives a place of its receiver to a caller that only reads it.
package summaries

// Counter counts from N in steps of Step.
type Counter struct {
	N    int
	Step int
}

// NewCounter gives a counter that starts at n. It returns the address of a
// local: nothing else has the local after the return.
//
//lean:ensures result != nil && result.N == n && result.Step == 1
func NewCounter(n int) *Counter {
	c := Counter{N: n, Step: 1}
	return &c
}

// Next gives the next value of c. It only reads c, and does not keep it.
//
//lean:requires c != nil && -1000000 < c.N && c.N < 1000000 && -1000000 < c.Step && c.Step < 1000000
//lean:ensures result == c.N + c.Step
func (c *Counter) Next() int {
	return c.N + c.Step
}

// Ahead gives the value after n in steps of 2. Next has a pointer receiver,
// so Go takes the address of the value c; Next does not keep it.
//
//lean:requires -1000000 < n && n < 1000000
//lean:ensures result == n + 2
func Ahead(n int) int {
	c := Counter{N: n, Step: 2}
	return c.Next()
}

// Point is a point.
type Point struct {
	X, Y int
}

// sum reads a point through its address.
//
//lean:requires p != nil && -1000000 < p.X && p.X < 1000000 && -1000000 < p.Y && p.Y < 1000000
//lean:ensures result == p.X + p.Y
func sum(p *Point) int {
	return p.X + p.Y
}

// Shifted gives x + y, and then moves the point: sum does not keep the
// address of p, so the write after the call is not seen by anything else.
//
//lean:requires -1000000 < x && x < 1000000 && -1000000 < y && y < 1000000
//lean:ensures result == x + y + 1
func Shifted(x, y int) int {
	p := Point{X: x, Y: y}
	s := sum(&p)
	p.X = 1
	return s + p.X
}

// Node is a node of a list.
type Node struct {
	Val  int
	Next *Node
}

// List is a list.
type List struct {
	head *Node
}

// Front gives the first node of l: a place of l, not a new node.
//
//lean:requires l != nil
//lean:ensures (result == nil) == (l.head == nil)
//lean:ensures result != nil ==> result.Val == l.head.Val
func (l *List) Front() *Node {
	return l.head
}

// First gives the value of the first node of l, or 0. It only reads
// through the place that Front gives.
//
//lean:requires l != nil
//lean:ensures l.head == nil ==> result == 0
//lean:ensures l.head != nil ==> result == l.head.Val
func First(l *List) int {
	n := l.Front()
	if n == nil {
		return 0
	}
	return n.Val
}
