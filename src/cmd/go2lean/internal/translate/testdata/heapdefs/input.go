package heapdefs

// Node is a node of a singly linked list.
//
//lean:heap
type Node struct {
	V    int
	next *Node
}

// Box holds a count and a list.
//
//lean:heap
type Box struct {
	n    int
	head *Node
}

// short is a definition for contracts: the list from p has fewer than k
// nodes.
//
//lean:def ((h.heapNode.reach Node.next p).length : Int) < k.toInt
func short(p *Node, k int) bool { return true }

// grew is a definition that reads the heap h0 at the call (ensures only).
//
//lean:def (Heap.at! h b).n = (Heap.at! h0 b).n + 1
func (b *Box) grew() bool { return false }

// Set writes one field of a node: the frame keeps the links and the other
// stores.
//
//lean:requires p != nil
//lean:ensures p.V == v && p.next == old(p.next)
func Set(p *Node, v int) {
	p.V = v
}

// Next reads the heap and changes nothing: the frame keeps every store.
//
//lean:requires p != nil
//lean:ensures result == p.next
func Next(p *Node) *Node {
	return p.next
}

// Bump changes the count of a box.
//
//lean:requires b != nil && b.n < 100
//lean:ensures b.grew()
func Bump(b *Box) {
	b.n++
}

// Push adds a node at the front: it allocates, so the frame says nothing of
// the nodes.
//
//lean:requires b != nil
//lean:ensures b.head != nil && b.head.V == v
func Push(b *Box, v int) {
	b.head = &Node{V: v, next: b.head}
}

// Sum walks a list with a loop invariant over the heap.
//
//lean:requires short(p, 10)
//lean:ensures short(p, 10)
func Sum(p *Node) int {
	s := 0
	//lean:invariant short(p, 10)
	//lean:decreases length(p)
	for p != nil {
		s += p.V
		p = p.next
	}
	return s
}
