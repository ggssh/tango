// Package variadic has variadic functions and calls, for go2lean issue #67.
// In the model, the ... parameter is a slice. A call with separate
// arguments makes a new slice of them, and a call f(s...) passes s.
package variadic

// Count gives the number of its arguments.
//
//lean:ensures result == len(xs)
func Count(xs ...int) int {
	return len(xs)
}

// First gives its first argument after d, or d if it has none.
//
//lean:ensures len(xs) == 0 ==> result == d
//lean:ensures len(xs) > 0 ==> result == xs[0]
func First(d int, xs ...int) int {
	if len(xs) == 0 {
		return d
	}
	return xs[0]
}

// Three counts three separate arguments.
//
//lean:ensures result == 3
func Three(a, b, c int) int {
	return Count(a, b, c)
}

// None counts no arguments.
//
//lean:ensures result == 0
func None() int {
	return Count()
}

// FirstOf gives the first of separate arguments.
//
//lean:ensures result == a
func FirstOf(a, b int) int {
	return First(-1, a, b)
}

// FirstOfSlice passes a slice with s....
//
//lean:ensures len(s) > 0 ==> result == s[0]
func FirstOfSlice(s []int) int {
	return First(0, s...)
}

// Zero writes zero to each of its arguments.
//
//lean:ensures len(xs) == len(old(xs))
//lean:ensures forall i int :: 0 <= i && i < len(xs) ==> xs[i] == 0
func Zero(xs ...int) {
	//lean:invariant 0 <= i && i <= len(xs) && len(xs) == len(old(xs))
	//lean:invariant forall k int :: 0 <= k && k < i ==> xs[k] == 0
	//lean:decreases len(xs) - i
	for i := 0; i < len(xs); i++ {
		xs[i] = 0
	}
}

// ZeroAll passes its slice to Zero, which writes it: the caller sees the
// writes, as in Go.
//
//lean:ensures len(a) == len(old(a))
//lean:ensures forall i int :: 0 <= i && i < len(a) ==> a[i] == 0
func ZeroAll(a []int) {
	Zero(a...)
}

// Unchanged passes x as a separate argument to Zero. Go puts it in a new
// slice, so x does not change.
//
//lean:ensures result == x
func Unchanged(x int) int {
	Zero(x, x)
	return x
}
