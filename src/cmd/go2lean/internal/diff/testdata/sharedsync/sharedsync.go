// Package sharedsync uses atomics and a sync.Map that another goroutine can
// reach (issue #70): behind a pointer, or in the array of a slice. Go makes
// the operations atomic so that goroutines can share them: another goroutine
// can store a value between two operations of this one. So each contract
// below is false in Go. The model starts each such operation from a value of
// a new tick of the world (Std.syncShared), so no proof of these contracts
// goes through: TestSharedSync checks that go_verify fails on each, and
// proves that each function does not panic. The local forms, in
// examples/syncs, keep their proofs.
package sharedsync

import (
	"sync"
	"sync/atomic"
)

// Counter has atomic fields.
type Counter struct {
	n    atomic.Int64
	flag atomic.Bool
	x    int64
}

// SameLoad loads a field of a pointer two times.
//
//lean:ensures result
func (c *Counter) SameLoad() bool {
	if c == nil {
		return true
	}
	a := c.n.Load()
	b := c.n.Load()
	return a == b
}

// StoreLoad stores a value and loads it.
//
//lean:ensures result == v
func (c *Counter) StoreLoad(v int64) int64 {
	if c == nil {
		return v
	}
	c.n.Store(v)
	return c.n.Load()
}

// AddAdd adds one two times.
//
//lean:ensures result
func (c *Counter) AddAdd() bool {
	if c == nil {
		return true
	}
	a := c.n.Add(1)
	b := c.n.Add(1)
	return b == a+1
}

// Claimed sets the flag and loads it.
//
//lean:ensures result
func (c *Counter) Claimed() bool {
	if c == nil {
		return true
	}
	c.flag.CompareAndSwap(false, true)
	return c.flag.Load()
}

// Plain uses the functions of sync/atomic on a field through a pointer.
//
//lean:ensures result
func Plain(p *Counter) bool {
	if p == nil {
		return true
	}
	atomic.StoreInt64(&p.x, 7)
	return atomic.LoadInt64(&p.x) == 7
}

// Elems stores and loads an element of a slice.
//
//lean:ensures result == 3
func Elems(xs []atomic.Int32) int32 {
	if len(xs) == 0 {
		return 3
	}
	xs[0].Store(3)
	return xs[0].Load()
}

// MapStoreLoad stores a key in a sync.Map of a slice and loads it.
//
//lean:ensures result
func MapStoreLoad(ms []sync.Map) bool {
	if len(ms) == 0 {
		return true
	}
	ms[0].Store("a", 1)
	_, ok := ms[0].Load("a")
	return ok
}

// Run calls the methods on a new Counter, for the differential test: with
// one goroutine, Go gives the values of the sequential model.
//
//lean:ensures true
func Run(v int64) []int64 {
	c := &Counter{}
	var out []int64
	a := c.StoreLoad(v)
	out = append(out, a)
	same := c.SameLoad()
	if same {
		out = append(out, 1)
	}
	two := c.AddAdd()
	if two {
		out = append(out, 2)
	}
	out = append(out, c.n.Load())
	claimed := c.Claimed()
	if claimed {
		out = append(out, 3)
	}
	plain := Plain(c)
	if plain {
		out = append(out, 4)
	}
	xs := make([]atomic.Int32, 2)
	e := Elems(xs)
	out = append(out, int64(e))
	ms := make([]sync.Map, 1)
	ok := MapStoreLoad(ms)
	if ok {
		out = append(out, 5)
	}
	return out
}
