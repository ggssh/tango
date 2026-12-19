package pkgstatesystem

// A package-level variable that changes, in a concurrent program, is
// rejected: its state machine has no state of the package (issue #134).

var hits int

func worker() {
	hits++
}

// Main starts the worker.
//
//lean:system
func Main() {
	go worker()
	go worker()
}
