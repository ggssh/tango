// Package heap is the differential test of the heap of marked types (issue
// #90): each function makes its nodes, so run-diff can call it with
// integers, and compares the results and the panics of Go and of the model.
package heap

// Node is a node of a list, or of a cycle.
//
//lean:heap
type Node struct {
	Val        int
	Next, Prev *Node
}

// Box holds a node and a count.
//
//lean:heap
type Box struct {
	N     *Node
	Count int
	Seen  map[int]*Node
	Order []*Node
}

// NilRead reads a field of nil when k is even: a panic in Go and in the
// model.
func NilRead(k int) int {
	var p *Node
	if k%2 != 0 {
		p = &Node{Val: k}
	}
	return p.Val
}

// NilWrite writes a field of nil when k is odd.
func NilWrite(k int) int {
	n := &Node{Val: 1}
	if k%2 != 0 {
		n = n.Next
	}
	n.Val = k
	return n.Val
}

// NilNext reads past the end of a list of k nodes.
func NilNext(k int) int {
	head := build(k % 4)
	return head.Next.Next.Val
}

// build makes a list of n nodes, with the values 1 to n.
func build(n int) *Node {
	var head *Node
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		head = &Node{Val: n - i, Next: head}
		if head.Next != nil {
			head.Next.Prev = head
		}
	}
	return head
}

// Alias writes through one pointer and reads through another to the same
// node.
func Alias(a, b int) int {
	p := &Node{Val: a}
	q := p
	q.Val = b
	p.Val += 1
	return q.Val*1000 + p.Val
}

// AliasField writes a node through two paths: a field of another node, and
// a variable.
func AliasField(a int) int {
	x := &Node{Val: 1}
	y := &Node{Val: 2, Next: x}
	y.Next.Val = a
	x.Next = y
	x.Next.Next.Val += 5
	return x.Val + y.Val*10
}

// Same compares two addresses: the same node, or two nodes with the same
// value.
func Same(a int) int {
	p := &Node{Val: a}
	q := &Node{Val: a}
	r := p
	n := 0
	if p == r {
		n += 1
	}
	if p == q {
		n += 10
	}
	if p != q {
		n += 100
	}
	return n
}

// Cycle makes a cycle of three nodes and walks it k times.
func Cycle(k int) int {
	a := &Node{Val: 1}
	b := &Node{Val: 2, Next: a}
	c := &Node{Val: 3, Next: b}
	a.Next = c
	p := a
	sum := 0
	m := k % 50
	//lean:decreases m - i
	for i := 0; i < m; i++ {
		sum = sum*3 + p.Val
		p = p.Next
	}
	return sum
}

// SelfLoop makes a node that points to itself, and writes it through the
// loop.
func SelfLoop(v int) int {
	n := &Node{Val: v}
	n.Next = n
	n.Prev = n.Next.Next
	n.Next.Next.Prev.Val *= 2
	return n.Val
}

// Walk sums the list of k nodes with a walk p = p.Next.
func Walk(k int) int {
	head := build(k % 20)
	sum := 0
	//lean:decreases length(p)
	for p := head; p != nil; p = p.Next {
		sum = sum*2 + p.Val
	}
	return sum
}

// Remove takes the node with the value v out of a doubly linked list of k
// nodes, and gives the values from the front and from the back.
func Remove(k, v int) []int {
	head := build(k % 8)
	var tail *Node
	//lean:decreases length(p)
	for p := head; p != nil; p = p.Next {
		tail = p
	}
	//lean:decreases length(p)
	for p := head; p != nil; p = p.Next {
		if p.Val == v%8 {
			if p.Prev != nil {
				p.Prev.Next = p.Next
			} else {
				head = p.Next
			}
			if p.Next != nil {
				p.Next.Prev = p.Prev
			} else {
				tail = p.Prev
			}
			break
		}
	}
	var out []int
	//lean:decreases length(p)
	for p := head; p != nil; p = p.Next {
		out = append(out, p.Val)
	}
	//lean:decreases length(p)
	for p := tail; p != nil; p = p.Prev {
		out = append(out, -p.Val)
	}
	return out
}

// Boxes keeps the nodes in a map and a slice of a box, and in a local slice
// of addresses.
func Boxes(k int) int {
	b := &Box{Seen: map[int]*Node{}}
	var local []*Node
	m := k % 6
	//lean:decreases m - i
	for i := 0; i < m; i++ {
		n := &Node{Val: i}
		b.Seen[i%3] = n
		b.Order = append(b.Order, n)
		local = append(local, n)
		b.Count++
	}
	if m > 2 {
		b.Seen[1].Val += 100
		delete(b.Seen, 0)
		local[0].Val -= 7
	}
	sum := b.Count * 1000
	//lean:decreases m - i
	for i := 0; i < m; i++ {
		sum += b.Order[i].Val * (i + 1)
	}
	if n, ok := b.Seen[0]; ok {
		sum += n.Val
	}
	return sum + len(b.Seen)
}

// NilBox reads the node of a box that has none.
func NilBox(k int) int {
	b := &Box{}
	if k > 0 {
		b.N = &Node{Val: k}
	}
	return b.N.Val
}

// Fresh makes a node with new and sets it through a pointer that a call
// gives back.
func Fresh(v int) int {
	n := new(Node)
	set(n, v)
	set(id(n), v+1)
	return n.Val
}

func set(n *Node, v int) {
	n.Val = v
}

func id(n *Node) *Node {
	return n
}
