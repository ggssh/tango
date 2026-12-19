// Package stats uses a standard library function with a Lean model
// (sort.Ints), for go2lean issue #6.
package stats

import "sort"

// Median sorts a and returns its middle element.
//
//lean:requires len(a) > 0
//lean:ensures  len(a) == len(old(a)) && perm(a, old(a))
//lean:ensures  forall p, q int :: 0 <= p && p <= q && q < len(a) ==> a[p] <= a[q]
//lean:ensures  result == a[len(a)/2]
func Median(a []int) int {
	sort.Ints(a)
	return a[len(a)/2]
}

// Trusted has a body that go2lean does not translate (a closure). Its
// contract is an assumption, and the axiom check lists it.
//
//lean:trusted
//lean:requires x >= 0 && x <= 1000
//lean:ensures  result == 2*x
func Trusted(x int) int {
	double := func(y int) int { return y + y }
	return double(x)
}

// UsesTrusted calls Trusted; its proof uses the trusted contract.
//
//lean:requires x >= 0 && x <= 100
//lean:ensures  result == 2*x + 1
func UsesTrusted(x int) int {
	return Trusted(x) + 1
}
