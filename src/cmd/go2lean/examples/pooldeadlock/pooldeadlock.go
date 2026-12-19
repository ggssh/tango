// Package pooldeadlock is a worker pool, for go2lean issue #7.
package pooldeadlock

import "sync"

const (
	workers = 2
	jobs    = 3
)

// Pool starts the workers, sends them the jobs, waits for them, and reads
// the results.
//
// DEFECT (on purpose): the results channel has room for 2 of the 3
// results, and Pool waits for the workers before it reads the results. The
// third send blocks, so wg.Wait never returns: a deadlock. go2lean explore
// finds it.
//
//lean:system
func Pool() {
	jobCh := make(chan int, 2)
	resultCh := make(chan int, 2)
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
