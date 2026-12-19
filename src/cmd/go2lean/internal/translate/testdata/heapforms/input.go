package heapforms

import "time"

// Node is a node of a graph: it can point to itself.
//
//lean:heap
type Node struct {
	Val  int
	Next *Node
	Tags []int
}

// Tree has a map of nodes.
//
//lean:heap
type Tree struct {
	Kids map[string]*Node
}

// Pair is a value of the value model with two addresses in it.
type Pair struct {
	A, B *Node
}

// New makes a node with new(T).
func New(v int) *Node {
	n := new(Node)
	n.Val = v
	return n
}

// Same compares two addresses.
//
//lean:ensures result == (p == q)
func Same(p, q *Node) bool {
	return p == q
}

// Swap swaps the nodes at two pointers: *p and *q.
//
//lean:requires p != nil && q != nil
func Swap(p, q *Node) {
	if p == q {
		return
	}
	v := p.Val
	p.Val = q.Val
	q.Val = v
}

// Cycle makes a cycle of two nodes and walks it k times.
//
//lean:requires k >= 0 && k < 100
func Cycle(k int) int {
	a := &Node{Val: 1}
	b := &Node{Val: 2, Next: a}
	a.Next = b
	p := a
	sum := 0
	//lean:decreases k - i
	for i := 0; i < k; i++ {
		sum += p.Val
		p = p.Next
	}
	return sum
}

// Tag appends to the slice of a node and reads it.
//
//lean:requires n != nil
//lean:may_panic
func Tag(n *Node, t int) int {
	n.Tags = append(n.Tags, t)
	n.Tags[0] = t + 1
	return len(n.Tags)
}

// Kid puts a node in the map of a tree.
//
//lean:requires n != nil
//lean:may_panic
func Kid(n *Tree, name string) *Node {
	if n.Kids == nil {
		n.Kids = map[string]*Node{}
	}
	k := &Node{Val: len(n.Kids)}
	n.Kids[name] = k
	return n.Kids[name]
}

// Collect puts the nodes of a chain in a slice of addresses.
//
//lean:may_panic
func Collect(n *Node, max int) []*Node {
	var out []*Node
	//lean:decreases max - len(out)
	for p := n; p != nil && len(out) < max; p = p.Next {
		out = append(out, p)
	}
	return out
}

// Both makes a pair of addresses, a value of the value model.
func Both(v int) Pair {
	a := New(v)
	return Pair{A: a, B: a}
}

// Load reads the node with *p.
//
//lean:requires p != nil
func Load(p *Node) int {
	return p.Val
}

// Stamp reads the clock and the heap: an input in HeapM.
//
//lean:requires n != nil
func Stamp(n *Node) int64 {
	t := time.Now()
	n.Val = 7
	return t.Unix()
}

// Clock reads only the clock: it is in GoIO.
func Clock() int64 {
	return time.Now().Unix()
}

// Both2 reads the clock in GoIO and the heap: a call of a GoIO function in
// HeapM.
func Both2() int {
	c := Clock()
	n := New(int(c))
	return n.Val
}
