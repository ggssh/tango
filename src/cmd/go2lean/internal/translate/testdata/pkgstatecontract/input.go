// Package pkgstatecontract has contracts that read package-level variables
// that change where the model has no state (issue #134).
package pkgstatecontract

var count int

func Inc() {
	count++
}

// Contract reads count, but runs in GoM.
//
//lean:ensures result == count
func Contract(x int) int {
	return x
}

// Old names count at the call, in a loop invariant of a function in GoM.
//
//lean:ensures result >= 0
func Old(n int) int {
	s := 0
	//lean:invariant s >= old(count)
	for i := 0; i < n; i++ {
		s++
	}
	return s
}
