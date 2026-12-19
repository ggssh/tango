// Package mathx contains small pure-Go algorithms used by the Tango Verify
// integration tests.
package mathx

// Clamp returns x limited to the closed interval [lo, hi].
//
//lean:requires lo <= hi
//lean:ensures lo <= result && result <= hi
//lean:ensures x < lo ==> result == lo
//lean:ensures lo <= x && x <= hi ==> result == x
func Clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// Gcd returns the greatest common divisor of a and b.
//
//lean:requires a >= 0 && b >= 0
//lean:ensures result >= 0
//lean:ensures (result == 0) == (a == 0 && b == 0)
func Gcd(a, b int) int {
	x, y := a, b
	//lean:invariant x >= 0 && y >= 0
	//lean:invariant (x == 0 && y == 0) == (a == 0 && b == 0)
	//lean:decreases y
	for y != 0 {
		x, y = y, x%y
	}
	return x
}

// Isqrt returns the largest r such that r*r <= n.
//
//lean:requires n >= 0
//lean:ensures result >= 0 && result*result <= n && n < (result+1)*(result+1)
func Isqrt(n int) int {
	r := 0
	//lean:invariant 0 <= r && r*r <= n
	//lean:decreases n - r
	for r+1 <= n/(r+1) {
		r++
	}
	return r
}

// Search returns the first index i where a[i] >= target, or len(a).
// The slice must be sorted in nondecreasing order.
//
//lean:requires forall i, j int :: 0 <= i && i <= j && j < len(a) ==> a[i] <= a[j]
//lean:ensures 0 <= result && result <= len(a)
//lean:ensures forall i int :: 0 <= i && i < result ==> a[i] < target
//lean:ensures forall i int :: result <= i && i < len(a) ==> target <= a[i]
func Search(a []int64, target int64) int {
	lo, hi := 0, len(a)
	//lean:invariant 0 <= lo && lo <= hi && hi <= len(a)
	//lean:invariant forall i int :: 0 <= i && i < lo ==> a[i] < target
	//lean:invariant forall i int :: hi <= i && i < len(a) ==> target <= a[i]
	//lean:decreases hi - lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
