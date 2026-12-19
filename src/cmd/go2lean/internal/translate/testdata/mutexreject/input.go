package mutexreject

import "sync"

var mu sync.Mutex

type Cache struct {
	mu sync.RWMutex
	n  int
}

func Twice() {
	mu.Lock()
	mu.Lock()
	mu.Unlock()
}

func UnlockTwice() {
	mu.Lock()
	mu.Unlock()
	mu.Unlock()
}

func DeferAndUnlock(n int) int {
	mu.Lock()
	defer mu.Unlock()
	if n > 0 {
		return n
	}
	mu.Unlock()
	return 0
}

func (c *Cache) Upgrade() int {
	c.mu.RLock()
	c.mu.Lock()
	return c.n
}

func (c *Cache) WrongUnlock() int {
	c.mu.RLock()
	defer c.mu.Unlock()
	return c.n
}

func (c *Cache) ReadWhileWriting() int {
	c.mu.Lock()
	c.mu.RLock()
	return c.n
}

func BothBranches(b bool) {
	if b {
		mu.Unlock()
	} else {
		mu.Lock()
		mu.Unlock()
	}
	mu.Unlock()
}

func InLoop(n int) {
	//lean:decreases n
	for n > 0 {
		mu.Lock()
		mu.Lock()
		n--
	}
}
