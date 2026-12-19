// Package aliases gives a second name to a known place, for go2lean issue
// #86: the address of a variable, of an element and of a field, the head
// of a list, and a part of a slice. Each name is the place itself, so a
// write through one name is seen through the other, as in Go.
package aliases

// Point is a point.
type Point struct {
	X, Y int
}

// Moved gives a point at (x, y), set through its address.
//
//lean:ensures result.X == x && result.Y == y
func Moved(x, y int) Point {
	var p Point
	q := &p
	q.X = x
	q.Y = y
	return p
}

// Inc adds one to element i of a through its address. The new value of
// i does not move the address.
//
//lean:requires 0 <= i && i < len(a) && a[i] < 1000000
//lean:ensures len(a) == len(old(a)) && a[old(i)] == old(a)[old(i)] + 1
func Inc(a []int, i int) {
	e := &a[i]
	i = 0
	*e += 1
}

// Node is a node of a list.
type Node struct {
	Val  int
	Next *Node
}

// List is a list with its length.
type List struct {
	head *Node
	n    int
}

// SetFirst writes v to the first node of l, through a name for l.head.
//
//lean:requires l != nil
//lean:ensures l != nil && l.n == old(l).n
//lean:ensures l.head == nil || l.head.Val == v
func SetFirst(l *List, v int) {
	n := l.head
	if n != nil {
		n.Val = v
	}
}

// Fill sets the elements i to j-1 of a to v, through the window w. The
// others do not change.
//
//lean:requires 0 <= i && i <= j && j <= len(a)
//lean:ensures len(a) == len(old(a))
//lean:ensures forall k int :: i <= k && k < j ==> a[k] == v
//lean:ensures forall k int :: 0 <= k && k < len(a) && !(i <= k && k < j) ==> a[k] == old(a)[k]
func Fill(a []int, i, j, v int) {
	w := a[i:j]
	//lean:invariant 0 <= k && k <= j - i && len(a) == len(old(a))
	//lean:invariant forall t int :: i <= t && t < i + k ==> a[t] == v
	//lean:invariant forall t int :: 0 <= t && t < len(a) && !(i <= t && t < i + k) ==> a[t] == old(a)[t]
	//lean:decreases j - i - k
	for k := 0; k < j-i; k++ {
		w[k] = v
	}
}
