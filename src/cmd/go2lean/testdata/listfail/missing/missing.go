// Package missing imports a package that does not exist, so go list fails
// on it.
package missing

import "example.com/listfail/nothere"

//lean:ensures result >= 0
func F() int {
	return nothere.N
}
