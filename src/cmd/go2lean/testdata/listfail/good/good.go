// Package good is read, even though go list fails on the other packages of
// the module.
package good

import "os"

//lean:ensures result >= 0
func Port() int {
	if _, err := os.Hostname(); err != nil {
		return 0
	}
	return 80
}
