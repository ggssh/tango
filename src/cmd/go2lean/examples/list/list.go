// Package list is a singly linked list, for go2lean issue #5.
package list

// Node is an element of a list.
type Node struct {
	Val  int
	Next *Node
}

// List is a list with its length.
type List struct {
	head *Node
	n    int
}

// PushFront adds v at the front.
//
//lean:requires l != nil && l.n == length(l.head) && l.n < 1000000
//lean:ensures  l != nil && l.head != nil && l.head.Val == v
//lean:ensures  l.n == old(l).n + 1 && l.n == length(l.head)
func (l *List) PushFront(v int) {
	l.head = &Node{Val: v, Next: l.head}
	l.n++
}

// PopFront removes the first element and returns it.
//
//lean:requires l != nil && l.n == length(l.head)
//lean:ensures  l != nil && l.n == length(l.head)
//lean:ensures  ok == (old(l).head != nil)
//lean:ensures  ok ==> v == old(l).head.Val && l.n == old(l).n - 1
func (l *List) PopFront() (v int, ok bool) {
	if l.head == nil {
		return 0, false
	}
	v = l.head.Val
	l.head = l.head.Next
	l.n--
	return v, true
}

// Len counts the nodes: it walks the list.
//
//lean:requires l != nil && length(l.head) < 1<<62
//lean:ensures  result == length(l.head)
func (l *List) Len() int {
	c := 0
	p := l.head
	//lean:invariant c + length(p) == length(l.head) && c >= 0
	//lean:decreases length(p)
	for p != nil {
		c++
		p = p.Next
	}
	return c
}
