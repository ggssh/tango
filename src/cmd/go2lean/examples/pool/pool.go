// Package pool is a worker pool, for go2lean issue #7.
package pool

import "sync"

const (
	workers = 2
	jobs    = 3
)

// Pool starts the workers, sends them the jobs, waits for them, and reads
// the results.
//
// The results channel has room for all the results, so the workers can finish before Pool reads them.
//
//lean:system
func Pool() {
	jobCh := make(chan int, 2)
	resultCh := make(chan int, 3)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go worker(jobCh, resultCh, &wg)
	}
	for j := 0; j < jobs; j++ {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()
	close(resultCh)
	for range resultCh {
	}
}

func worker(jobCh <-chan int, resultCh chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobCh {
		resultCh <- 2 * j
	}
}
