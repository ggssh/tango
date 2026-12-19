// Package stack is a stack of integers in a linked list, for go2lean issue
// #90: its nodes are in the heap of marked types (//lean:heap), and the
// contracts read the nodes.
package stack

// Node is a node of the list: a value and the node below it.
//
//lean:heap
type Node struct {
	Val  int
	next *Node
}

// Stack is a stack: top is the node on top, n the number of values.
//
//lean:heap
type Stack struct {
	top *Node
	n   int
}

// peeks tells if v is on top of the stack: a definition for contracts. A
// contract means the Lean body in the comment. go2lean does not translate
// the Go body and does not check it against the Lean body: the Go body is
// for tests (stack_test.go).
//
//lean:def ∃ r, (Heap.at! h s).top = some r ∧ (h.heapNode.read r).Val = v
func (s *Stack) peeks(v int) bool {
	return s.top != nil && s.top.Val == v
}

// New makes an empty stack.
//
//lean:ensures result != nil && result.top == nil && result.n == 0
func New() *Stack {
	return &Stack{}
}

// Push puts v on top. The node below the new one is the old top.
//
//lean:requires s != nil && s.n < 1000000
//lean:ensures s.peeks(v) && s.top.next == old(s.top) && s.n == old(s.n)+1
func (s *Stack) Push(v int) {
	s.top = &Node{Val: v, next: s.top}
	s.n++
}

// Pop takes the value on top. The node below it is the new top.
//
//lean:requires s != nil && s.top != nil && s.n > 0
//lean:ensures result == old(s.top.Val) && s.top == old(s.top.next) && s.n == old(s.n)-1
func (s *Stack) Pop() int {
	t := s.top
	s.top = t.next
	s.n--
	return t.Val
}

// Len is the number of values. It changes nothing: the default frame of
// the contract says so.
//
//lean:requires s != nil
//lean:ensures result == s.n
func (s *Stack) Len() int {
	return s.n
}
