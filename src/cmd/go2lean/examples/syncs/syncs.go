// Package syncs has sync/atomic and sync.Map, for go2lean issue #70. With
// one goroutine an atomic operation is a plain operation, and a sync.Map is a
// map that is never nil. A method that changes the value gives the new value
// to the caller, as the methods of strings.Builder do. An atomic behind a
// pointer (the field of *Counter) is memory that another goroutine can
// change: each Add or Load of it gives the Counter a value that the model
// does not know (issue #152), so Inc and Get have no contract about the
// count, and Get writes its receiver as Inc does. The functions with
// an atomic in a local variable have exact contracts.
package syncs

import (
	"sync"
	"sync/atomic"
)

// Counter counts with an atomic value.
type Counter struct {
	n atomic.Int64
}

// Inc adds one and gives the new count.
//
//lean:requires c != nil
func (c *Counter) Inc() int64 {
	return c.n.Add(1)
}

// Get gives the count.
//
//lean:requires c != nil
func (c *Counter) Get() int64 {
	return c.n.Load()
}

// CountTo adds one n times.
//
//lean:requires 0 <= n && n <= 1000
//lean:ensures result == n
func CountTo(n int) int {
	var c atomic.Int64
	//lean:invariant 0 <= i && i <= n && c.Load() == int64(i)
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		c.Add(1)
	}
	return int(c.Load())
}

// AddAll adds the elements and gives the sum, with wrap-around as in Go.
//
//lean:requires len(xs) < 1000
func AddAll(xs []int32) int32 {
	var c atomic.Int32
	//lean:invariant 0 <= i && i <= len(xs)
	//lean:decreases len(xs) - i
	for i := 0; i < len(xs); i++ {
		c.Add(xs[i])
	}
	return c.Load()
}

// Swap stores v and gives the old value.
//
//lean:ensures result == old
func Swap(old, v uint64) uint64 {
	var c atomic.Uint64
	c.Store(old)
	return c.Swap(v)
}

// SwapNew stores v and gives the new value.
//
//lean:ensures result == v
func SwapNew(old, v uint64) uint64 {
	var c atomic.Uint64
	c.Store(old)
	c.Swap(v)
	return c.Load()
}

// Claim sets the flag once: it gives true the first time only.
//
//lean:ensures result == !already
func Claim(already bool) bool {
	var f atomic.Bool
	f.Store(already)
	return f.CompareAndSwap(false, true)
}

// CAS gives the value after a compare and swap of old to new.
//
//lean:ensures (cur == old && result == new) || (cur != old && result == cur)
func CAS(cur, old, new int32) int32 {
	var c atomic.Int32
	c.Store(cur)
	c.CompareAndSwap(old, new)
	return c.Load()
}

// Total uses the functions of sync/atomic on an int64 variable.
//
//lean:requires 0 <= d && d < 1000000 && 0 <= x && x < 1000000
//lean:ensures result == x + d
func Total(x, d int64) int64 {
	atomic.AddInt64(&x, d)
	return atomic.LoadInt64(&x)
}

// Cas uses atomic.CompareAndSwapUint32.
//
//lean:ensures result == (x == old)
func Cas(x, old, new uint32) bool {
	return atomic.CompareAndSwapUint32(&x, old, new)
}

// Remember stores a count for a name and gives the count for another name.
//
//lean:ensures result == 0 || result == 1
func Remember(name, other string) int {
	var m sync.Map
	m.Store(name, 1)
	v, ok := m.Load(other)
	if !ok {
		return 0
	}
	return v.(int)
}

// Lookup gives the value of a key and whether it is there.
//
//lean:ensures result == 7
func Lookup() int {
	var m sync.Map
	m.Store("a", 7)
	m.Store(1, "one")
	v, _ := m.Load("a")
	return v.(int)
}

// Once stores a value for the key, if there is none, and gives the value
// that is in the map.
//
//lean:ensures result == first
func Once(key string, first, second int) int {
	var m sync.Map
	m.LoadOrStore(key, first)
	v, _ := m.LoadOrStore(key, second)
	return v.(int)
}

// Forget stores and deletes a key.
//
//lean:ensures result == false
func Forget(key string) bool {
	var m sync.Map
	m.Store(key, 1)
	m.Delete(key)
	_, ok := m.Load(key)
	return ok
}

// Take deletes a key and gives its value.
//
//lean:ensures result == v
func Take(key string, v int) int {
	var m sync.Map
	m.Store(key, v)
	w, _ := m.LoadAndDelete(key)
	return w.(int)
}

// Types shows that two keys of different types are two keys.
//
//lean:ensures result == 2
func Types() int {
	var m sync.Map
	m.Store(1, "int")
	m.Store(int64(1), "int64")
	n := 0
	if _, ok := m.Load(1); ok {
		n++
	}
	if _, ok := m.Load(int64(1)); ok {
		n++
	}
	return n
}
