// Package x is in a directory whose name is not a Lean name: go-toml.
package x

// Clamp returns x, limited to the range lo to hi.
//
//lean:requires lo <= hi
//lean:ensures  lo <= result && result <= hi
func Clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
