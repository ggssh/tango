// Package sharedlock reads memory that a mutex guards, behind a pointer
// (issue #147). Another goroutine (of the caller, which the translator does
// not see) can hold the same pointer, take the lock between an Unlock and the
// next Lock, and change the memory: that is not a data race. So each
// contract with "false in Go" below is false in Go. The model gives the
// struct that holds the mutex a value of a new tick of the world at each
// Lock and RLock (Std.lockSharedPtr), so no proof of these contracts goes
// through: TestSharedLock checks that go_verify fails on each, and proves
// that each function does not panic. Reads and writes in one critical
// section keep their exact model: TestSharedLock proves the contracts of
// Section, Loop and LocalLock.
package sharedlock

import "sync"

// S has fields that mu guards, and a pointer to another struct with its own
// mutex.
type S struct {
	mu sync.Mutex
	x  int64
	rw sync.RWMutex
	y  int64
	in *Inner
}

// Inner has a field that its mutex guards.
type Inner struct {
	mu sync.Mutex
	z  int64
}

// Twice reads x in two critical sections: false in Go.
//
//lean:ensures result
func (s *S) Twice() bool {
	if s == nil {
		return true
	}
	s.mu.Lock()
	a := s.x
	s.mu.Unlock()
	s.mu.Lock()
	b := s.x
	s.mu.Unlock()
	return a == b
}

// WriteRead writes x in one critical section and reads it in the next: false
// in Go.
//
//lean:ensures result == v
func (s *S) WriteRead(v int64) int64 {
	if s == nil {
		return v
	}
	s.mu.Lock()
	s.x = v
	s.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.x
}

// Get reads x under the lock, with a deferred Unlock.
func (s *S) Get() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.x
}

// GetTwice calls Get two times: false in Go. The Lock in Get writes s, so the
// caller takes the new value back.
//
//lean:ensures result
func (s *S) GetTwice() bool {
	if s == nil {
		return true
	}
	a := s.Get()
	b := s.Get()
	return a == b
}

// Old says that Get gives the value of x at the call: false in Go.
//
//lean:ensures result == lean_old(s.x)
func (s *S) Old() int64 {
	if s == nil {
		return 0
	}
	return s.Get()
}

// RTwice reads y under two read locks of an RWMutex: false in Go.
//
//lean:ensures result
func (s *S) RTwice() bool {
	if s == nil {
		return true
	}
	s.rw.RLock()
	a := s.y
	s.rw.RUnlock()
	s.rw.RLock()
	defer s.rw.RUnlock()
	return a == s.y
}

// Deep reads z of the inner struct under its mutex, two times: false in Go.
//
//lean:ensures result
func (s *S) Deep() bool {
	if s == nil || s.in == nil {
		return true
	}
	s.in.mu.Lock()
	a := s.in.z
	s.in.mu.Unlock()
	s.in.mu.Lock()
	b := s.in.z
	s.in.mu.Unlock()
	return a == b
}

// Elems reads x of an element of a slice under its mutex, two times: false
// in Go (the array of a slice is shared).
//
//lean:ensures result
func Elems(xs []S) bool {
	if len(xs) == 0 {
		return true
	}
	xs[0].mu.Lock()
	a := xs[0].x
	xs[0].mu.Unlock()
	xs[0].mu.Lock()
	b := xs[0].x
	xs[0].mu.Unlock()
	return a == b
}

// Section writes and reads x in one critical section: true in Go, and
// proved.
//
//lean:ensures result
func (s *S) Section(v int64) bool {
	if s == nil {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.x
	b := s.x
	s.x = v
	return a == b && s.x == v
}

// Loop adds one n times, each time under the lock: the struct is new at each
// Lock in the loop.
//
//lean:requires s != nil
//lean:ensures s != nil
func (s *S) Loop(n int) {
	//lean:invariant s != nil
	//lean:decreases n
	for n > 0 {
		s.mu.Lock()
		s.x++
		s.mu.Unlock()
		n--
	}
}

// LocalLock locks a mutex of a local struct, which no other goroutine can
// reach: true in Go, and proved, in GoM.
//
//lean:ensures result
func LocalLock(v int64) bool {
	var s S
	s.mu.Lock()
	s.x = v
	s.mu.Unlock()
	s.mu.Lock()
	b := s.x
	s.mu.Unlock()
	return b == v
}

// FreshLock locks the mutex of a new *S in a local variable: the lock gives
// the variable a new value, so it is mutable in Lean (before the fix of
// issue #152 the Lean did not build).
func FreshLock(v int64) int64 {
	p := &S{x: v}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.x
}

// Run calls each function on a new *S, with one goroutine, for the
// differential test. A call of a method that locks writes s, so it is a
// statement.
func Run(v int64) int64 {
	s := &S{x: v, y: v + 1, in: &Inner{z: v + 2}}
	n := int64(0)
	t := s.Twice()
	if t {
		n++
	}
	w := s.WriteRead(v)
	n += w
	t = s.GetTwice()
	if t {
		n++
	}
	o := s.Old()
	n += o
	t = s.RTwice()
	if t {
		n++
	}
	t = s.Deep()
	if t {
		n++
	}
	t = s.Section(v + 3)
	if t {
		n++
	}
	if LocalLock(v) {
		n++
	}
	s.Loop(3)
	g := s.Get()
	return n + g + FreshLock(v)
}
