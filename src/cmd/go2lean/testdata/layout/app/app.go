// Package app calls the two packages named util.
package app

import (
	autil "example.com/layout/a/util"
	butil "example.com/layout/b/util"
)

// Same adds one to x and takes one from it.
//
//lean:requires -100 < x && x < 100
//lean:ensures  result == x
func Same(x int) int {
	return butil.Dec(autil.Inc(x))
}
