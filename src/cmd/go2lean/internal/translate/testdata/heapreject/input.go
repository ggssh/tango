package heapreject

// ID is not a struct.
//
//lean:heap
type ID int

// Config is not marked.
type Config struct{ N int }

// Node is a node of the heap.
//
//lean:heap
type Node struct {
	Val  int
	Next *Node
	Tags []int
}

// Bad has fields that the heap does not have.
//
//lean:heap
type Bad struct {
	Cfg  *Config
	F    func() int
	Any  any
	Kids map[string]*Bad
}

// A and B point to each other.
//
//lean:heap
type A struct{ B *B }

// B points to A.
//
//lean:heap
type B struct{ A *A }

var root = &Node{}

// Value has a value of a marked type.
func Value(n Node) int {
	return n.Val
}

// Lit reads the heap in a function literal.
func Lit(n *Node) int {
	f := func() int { return n.Val }
	return f()
}

// Get uses the heap.
func Get(n *Node) int {
	return n.Val
}

// AsValue uses a function of the heap as a value.
func AsValue() func(*Node) int {
	return Get
}

// CopyOut copies the slice of a node.
func CopyOut(n *Node) []int {
	s := n.Tags
	return s
}

// CopyIn puts a slice that is not new in a node.
func CopyIn(n *Node, xs []int) {
	n.Tags = xs
}

// Two assigns two places of the heap at one time.
func Two(n, m *Node) {
	n.Val, m.Val = m.Val, n.Val
}

// Order reads the pointer from the heap, and the value calls a function
// that writes the heap.
func Order(n *Node) {
	n.Next.Val = Set(n)
}

// Set writes the heap.
func Set(n *Node) int {
	n.Next = nil
	return 1
}

// Star copies a node with a slice.
func Star(n *Node) int {
	v := *n
	return v.Val
}

// Iface puts an address in an interface.
func Iface(n *Node) any {
	return n
}

// Walk walks a list without p = p.next.
func Walk(n *Node) int {
	c := 0
	//lean:decreases length(n)
	for n != nil {
		c++
		n = nil
	}
	return c
}

// Valuer is an interface that *Node implements.
type Valuer interface{ Value() int }

// Value reads the heap.
func (n *Node) Value() int { return n.Val }

// UseIface calls through the interface.
func UseIface(v Valuer) int { return v.Value() }

// Generic has a type parameter.
//
//lean:heap
type Generic[T any] struct{ X T }

// Make passes an address as an interface value.
func Make() int {
	return UseIface(&Node{Val: 3})
}
