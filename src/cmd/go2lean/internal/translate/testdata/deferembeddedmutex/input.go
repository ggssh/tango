package deferembeddedmutex

import "sync"

type cache struct {
	sync.Mutex
	n int
}

var c cache

func f() int {
	c.Lock()
	defer c.Unlock()
	return c.n
}
