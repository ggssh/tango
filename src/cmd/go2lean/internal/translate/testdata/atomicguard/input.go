package atomicguard

import (
	"sync"
	"sync/atomic"
)

type S struct {
	ready atomic.Bool
	n     atomic.Int64
	data  int64
	in    *Inner
}

type Inner struct {
	ready atomic.Bool
	z     int64
}

// Elem loads an element of a slice of atomics and reads through a pointer:
// an error. go2lean does not know what the atomic publishes.
func Elem(xs []atomic.Int32, s *S) int64 {
	if len(xs) > 0 && xs[0].Load() > 0 {
		return s.data
	}
	return 0
}

// ElemMap loads from an element of a slice of sync.Maps and reads a slice:
// an error.
func ElemMap(ms []sync.Map, xs []int) int {
	if len(ms) == 0 {
		return 0
	}
	_, ok := ms[0].Load("a")
	if ok {
		return len(xs)
	}
	return 0
}

// ElemStore stores an element of a slice of atomics: a release, no error.
func ElemStore(xs []atomic.Int32, s *S) int64 {
	if len(xs) > 0 {
		xs[0].Store(1)
	}
	return s.data
}

// Values has no parameter that reaches plain shared memory: no error.
func Values(x int, xs []atomic.Int32, ms []sync.Map) int32 {
	if len(ms) > 0 {
		ms[0].Load(1)
	}
	if len(xs) > 0 && xs[0].Load() > 0 {
		return xs[0].Load()
	}
	return int32(x)
}

// Mixed reads s in the statement of the Load: an error.
func (s *S) Mixed() bool {
	return s.data == 0 && s.ready.Load()
}

// Two loads two atomics of one struct in one statement: an error.
func (s *S) Two() bool {
	return s.ready.Load() && s.n.Load() > 0
}

// Spin loads in the condition of a loop: an error.
func (s *S) Spin() {
	//lean:decreases 0
	for !s.ready.Load() {
	}
}

// Cond loads an atomic of s.in in the right side of &&: an error.
func (s *S) Cond(x int) bool {
	return x > 0 && s.in.ready.Load()
}

// Literal loads in a function literal, which cannot read an input: an error.
func (s *S) Literal() bool {
	f := func() bool {
		return s.ready.Load()
	}
	return f()
}

// NilCheck compares s with nil in the statement of the Load: no error.
func (s *S) NilCheck() bool {
	return s != nil && s.ready.Load()
}

// Assign loads into a field of s: no error.
func (s *S) Assign() {
	s.data = s.n.Load()
}
