// Package madenames has methods named as the names that go2lean or Lean
// makes in the namespace of a type (issue #107): isNil and nil of the sum
// type of an interface, chainLength of a struct with a pointer to itself,
// errType_name and the others of an error type, and mk, rec, casesOn and
// the others that Lean makes for a structure and an inductive type. Each
// such method has a prime in Lean. Its output builds in Lean.
package madenames

// Shape is an interface: its sum type has the case nil and the function
// isNil.
type Shape interface {
	isNil() bool
	nil() int
	ctorIdx() int
}

// Sq is the case of Shape.
type Sq struct{ side int }

func (s Sq) isNil() bool  { return s.side == 0 }
func (s Sq) nil() int     { return s.side }
func (s Sq) ctorIdx() int { return 1 }

// Node has a pointer to itself: it has chainLength, chainLength_none and
// chainLength_some.
type Node struct {
	val  int
	next *Node
}

func (n Node) chainLength() int      { return n.val + chainLength(n.val) }
func (n Node) chainLength_none() int { return n.val }
func (n Node) chainLength_some() int { return n.val + 1 }
func (n Node) mk() int               { return n.val + 2 }
func (n Node) rec() int              { return n.val + 3 }
func (n Node) recOn() int            { return n.val + 4 }
func (n Node) casesOn() int          { return n.val + 5 }
func (n Node) noConfusion() int      { return n.val + 6 }
func (n Node) noConfusionType() int  { return n.val + 7 }
func (n Node) ctorIdx() int          { return n.val + 8 }
func (n Node) ctorElim() int         { return n.val + 9 }
func (n Node) ctorElimType() int     { return n.val + 10 }
func (n Node) below() int            { return n.val + 11 }
func (n Node) brecOn() int           { return n.val + 12 }

// Sum calls each method of Node.
func (n Node) Sum() int {
	return n.chainLength() + n.chainLength_none() + n.chainLength_some() + n.mk() + n.rec() +
		n.recOn() + n.casesOn() + n.noConfusion() + n.noConfusionType() + n.ctorIdx() +
		n.ctorElim() + n.ctorElimType() + n.below() + n.brecOn()
}

// chainLength is a function of the package with the name of a function
// that go2lean makes for Node: in a method of Node it has its full name.
func chainLength(x int) int { return x * 2 }

// NotFound is an error type: it has errType_name, errType_error and
// errType_unwrap.
type NotFound struct{ key string }

func (e NotFound) Error() string          { return "not found: " + e.key }
func (e NotFound) errType_name() string   { return e.key }
func (e NotFound) errType_error() string  { return e.key + "!" }
func (e NotFound) errType_unwrap() string { return e.key + "?" }

// Uses calls the methods of the interface and of the error type.
func Uses(s Shape, e NotFound) int {
	n := 0
	if s.isNil() {
		n++
	}
	n += s.nil() + s.ctorIdx()
	return n + len(e.errType_name()+e.errType_error()+e.errType_unwrap())
}
