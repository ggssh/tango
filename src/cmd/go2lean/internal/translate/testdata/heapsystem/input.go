package heapsystem

// The heap in a concurrent program is rejected: its state machine has no
// heap yet (issue #90).

// N is a node.
//
//lean:heap
type N struct {
	V    int
	next *N
}

func worker() {
	n := &N{}
	_ = n
}

// Main starts the worker.
//
//lean:system
func Main() {
	go worker()
}
