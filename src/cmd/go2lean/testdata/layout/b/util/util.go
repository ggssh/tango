// Package util has the name of the package in a/util.
package util

// Dec takes one from x.
//
//lean:requires x > -1000
//lean:ensures  result == x - 1
func Dec(x int) int {
	return x - 1
}
