// Package counters has package-level variables that change, for go2lean
// issue #134: a counter, a cache in a package map, a table that init fills
// and a function changes, and the top of a stack of //lean:heap nodes. Each
// is a field of the state of the package, and a contract can read it and its
// value at the call, old(v).
package counters

// calls counts the calls of Next.
var calls int

// Next counts a call and gives the number of calls so far.
//
//lean:requires calls < 1000000
//lean:ensures calls == old(calls)+1 && result == calls
func Next() int {
	calls++
	return calls
}

// Calls gives the number of calls of Next. It changes nothing: the default
// frame says so.
//
//lean:ensures result == calls
func Calls() int {
	return calls
}

// Drain counts the calls down to zero, in a loop whose condition and
// invariant read calls.
//
//lean:requires calls >= 0
//lean:ensures calls == 0 && len(doubles) == len(old(doubles))
func Drain() {
	//lean:invariant calls >= 0
	//lean:decreases calls
	for calls > 0 {
		calls--
	}
}

// doubles is a cache of doubles in a package map. A write to a nil map
// panics, so the contracts say that it is not nil.
var doubles = map[int]int{}

// Double gives 2*n, from the cache if it has it.
//
//lean:requires 0 <= n && n < 1000 && doubles != nil && len(doubles) < 1000000
//lean:ensures result == 2*n && doubles != nil && doubles[n] == 2*n
func Double(n int) int {
	if v, ok := doubles[n]; ok && v == 2*n {
		return v
	}
	doubles[n] = 2 * n
	return 2 * n
}

// Forget empties the cache.
//
//lean:ensures doubles != nil && len(doubles) == 0
func Forget() {
	doubles = map[int]int{}
}

// limits is filled by init, and SetLimit changes it.
var limits = map[string]int{}

func init() {
	limits["low"] = 1
	limits["high"] = 10
}

// SetLimit sets the limit of a name.
//
//lean:requires limits != nil && len(limits) < 1000000
//lean:ensures limits[name] == v
func SetLimit(name string, v int) {
	limits[name] = v
}

// Limit gives the limit of a name, or 0.
func Limit(name string) int {
	return limits[name]
}

// Node is a node of a stack.
//
//lean:heap
type Node struct {
	Val  int
	next *Node
}

// top is the top of the stack of the package.
var top *Node

// Push puts v on the stack of the package.
//
//lean:ensures top != nil && top.Val == v && top.next == old(top)
func Push(v int) {
	top = &Node{Val: v, next: top}
}

// Peek gives the value on top, or 0. It changes nothing.
func Peek() int {
	if top == nil {
		return 0
	}
	return top.Val
}
