// Package binsearch is a go2lean example with a loop.
//
// The Lean model is lean/Examples/Gen/BinSearch.lean, and the proof is
// lean/Examples/Proofs/BinSearch.lean.
//
// The syntax of forall in the contracts is provisional (issue #3).
package binsearch

// Search returns the first index i where a[i] >= target, or len(a) if there
// is no such index. a must be sorted.
//
//lean:requires forall i, j int :: 0 <= i && i <= j && j < len(a) ==> a[i] <= a[j]
//lean:ensures  0 <= result && result <= len(a)
//lean:ensures  forall i int :: 0 <= i && i < result ==> a[i] < target
//lean:ensures  forall i int :: result <= i && i < len(a) ==> target <= a[i]
func Search(a []int64, target int64) int {
	lo, hi := 0, len(a)
	//lean:invariant 0 <= lo && lo <= hi && hi <= len(a)
	//lean:invariant forall i int :: 0 <= i && i < lo ==> a[i] < target
	//lean:invariant forall i int :: hi <= i && i < len(a) ==> target <= a[i]
	//lean:decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2 // (lo+hi)/2 can overflow
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
