// Package mutex is mutual exclusion with sync.Mutex, for go2lean issue #8.
package mutex

import "sync"

// Run starts three workers. Each one takes the lock, sends its number while
// it holds the lock, and lets the lock go.
//
// The proofs: no deadlock and no panic (Run.safe); every execution ends with
// each goroutine at its end (Run.terminates); and so each goroutine that
// waits at mu.Lock gets the lock (Run.locksGranted, a leads_to property).
//
//lean:system
//lean:terminates
func Run() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	out := make(chan int, 3)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(i, &mu, &wg, out)
	}
	wg.Wait()
	close(out)
	for range out {
	}
}

func worker(id int, mu *sync.Mutex, wg *sync.WaitGroup, out chan<- int) {
	defer wg.Done()
	mu.Lock()
	out <- id
	mu.Unlock()
}
