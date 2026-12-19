package mutexmodels

import "sync"

var mu sync.Mutex

type Cache struct {
	mu sync.RWMutex
	n  int
}

// Release is right for a caller that holds mu.
func Release() {
	mu.Unlock()
}

// Relock drops the lock that the caller holds, and takes it again.
func Relock() {
	mu.Unlock()
	mu.Lock()
}

func Early(n int) int {
	mu.Lock()
	if n > 0 {
		mu.Unlock()
		return n
	}
	mu.Unlock()
	return 0
}

func Deferred(n int) int {
	mu.Lock()
	defer mu.Unlock()
	if n > 0 {
		return n
	}
	return 0
}

func OneBranch(b bool) {
	if b {
		mu.Lock()
	}
	mu.Unlock()
}

func Loop(n int) {
	//lean:decreases n
	for n > 0 {
		mu.Lock()
		mu.Unlock()
		n--
	}
	mu.Lock()
	mu.Unlock()
}

func (c *Cache) Get() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.n
}

func (c *Cache) Two() int {
	c.mu.RLock()
	c.mu.RLock()
	c.mu.RUnlock()
	c.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func Other(a, b *Cache) int {
	a.mu.Lock()
	b.mu.Lock()
	defer a.mu.Unlock()
	defer b.mu.Unlock()
	return a.n + b.n
}
