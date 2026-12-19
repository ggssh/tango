// Package util has the name of the package in b/util.
package util

// Inc adds one to x.
//
//lean:requires x < 1000
//lean:ensures  result == x + 1
func Inc(x int) int {
	return x + 1
}
