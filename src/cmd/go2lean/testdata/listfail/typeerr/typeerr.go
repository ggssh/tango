// Package typeerr does not compile, so go list -export fails on it.
package typeerr

//lean:ensures result >= 0
func F() int {
	return "not an int"
}
