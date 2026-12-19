// Package moves copies slices and maps where the copy is the same in Go and
// in the model, for go2lean issue #87: a move (the first name is not used
// after the copy) and a copy that is not written (neither name is written
// after the copy).
//
// The sizes are uint8, so that the differential test does not ask for a
// slice that is too large for memory.
package moves

// Stack is a stack of numbers.
type Stack struct {
	items []int
}

// NewStack gives a stack with the numbers 0 to n-1: the slice moves into
// the struct.
//
//lean:ensures len(result.items) == int(n)
//lean:ensures forall i int :: 0 <= i && i < int(n) ==> result.items[i] == i
func NewStack(n uint8) Stack {
	items := make([]int, n)
	//lean:invariant 0 <= i && i <= int(n) && len(items) == int(n)
	//lean:invariant forall k int :: 0 <= k && k < i ==> items[k] == k
	//lean:decreases int(n) - i
	for i := 0; i < int(n); i++ {
		items[i] = i
	}
	return Stack{items: items}
}

// Pop removes the top number and gives it: the field moves into a part of
// itself.
//
//lean:requires s != nil && len(s.items) > 0 && len(s.items) < 1000
//lean:ensures s != nil && len(s.items) == len(old(s).items) - 1
//lean:ensures result == old(s).items[len(old(s).items) - 1]
//lean:ensures forall i int :: 0 <= i && i < len(s.items) ==> s.items[i] == old(s).items[i]
func (s *Stack) Pop() int {
	n := len(s.items) - 1
	v := s.items[n]
	s.items[n] = 0
	s.items = s.items[:n]
	return v
}

// Replace puts a new slice of n zeros into the stack: the local moves into
// the field.
//
//lean:requires s != nil
//lean:ensures s != nil && len(s.items) == int(n)
func (s *Stack) Replace(n uint8) {
	fresh := make([]int, n)
	s.items = fresh
}

// Ends gives the first and the last number of a: b is a copy of a, and
// neither is written.
//
//lean:requires len(a) > 0
//lean:requires -1000 < a[0] && a[0] < 1000
//lean:requires -1000 < a[len(a) - 1] && a[len(a) - 1] < 1000
//lean:ensures r == a[0] + a[len(a) - 1]
func Ends(a []int) (r int) {
	b := a
	return a[0] + b[len(b)-1]
}

// Grown gives n zeros and then v: the result of append on a slice that is
// not used after it.
//
//lean:ensures len(result) == int(n) + 1
//lean:ensures result[int(n)] == v
//lean:ensures forall i int :: 0 <= i && i < int(n) ==> result[i] == 0
func Grown(n uint8, v int) []int {
	base := make([]int, n)
	out := append(base, v)
	return out
}

// Counts gives a map with one entry: m2 is a move of m.
//
//lean:ensures len(result) == 1 && result[k] == v
func Counts(k, v int) map[int]int {
	m := map[int]int{}
	m2 := m
	m2[k] = v
	return m2
}
