// Package lib is a package of another module than the module of
// testdata/needs.
package lib

// Point is a struct type.
type Point struct{ X, Y int }

// Parse gives the value of a digit.
func Parse(s string) int {
	if len(s) == 1 && s[0] >= '0' && s[0] <= '9' {
		return int(s[0] - '0')
	}
	return -1
}
