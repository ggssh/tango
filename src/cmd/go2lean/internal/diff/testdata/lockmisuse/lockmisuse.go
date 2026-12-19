// Package lockmisuse uses a mutex wrongly, in ways that the translator does
// not find: a mutex has no state in the model (lean/Go2Lean/Sys.lean), so a
// proof says that these functions return, while Go stops with a fatal error.
// TestLockMisuse checks that the differential test shows the difference.
package lockmisuse

import (
	"os"
	"sync"
)

var mu sync.Mutex

// Release unlocks mu if n is negative. It is right for a caller that holds
// mu; the differential test does not hold it, so Go stops with "sync: unlock
// of unlocked mutex".
//
//lean:ensures result == n
func Release(n int) int {
	if n < 0 {
		mu.Unlock()
	}
	return n
}

func lock() {
	mu.Lock()
}

// Twice locks mu two times if n is more than 5: a deadlock in Go, which the
// run time finds because no other goroutine can unlock mu. The translator
// finds a second Lock in one function, not through another function.
//
//lean:ensures result == n
func Twice(n int) int {
	if n > 5 {
		lock()
		lock()
	}
	return n
}

// Exit ends the program with the status n if n is not 0. The model agrees
// with Go here: this checks that the status is compared.
//
//lean:may_panic
//lean:ensures result == 0
func Exit(n int) int {
	if n != 0 {
		os.Exit(n)
	}
	return n
}
