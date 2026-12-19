// Package sharedatomic reads memory that an atomic publishes, behind a
// pointer (issue #152). Another goroutine (of the caller, which the
// translator does not see) can hold the same pointer, write the struct, and
// then write the atomic (s.data = v, then s.ready.Store(true)): a Load that
// sees the atomic sees the struct too, and that is not a data race. So each
// contract with "false in Go" below is false in Go. The model gives the
// struct that holds the atomic a value of a new tick of the world before
// each acquire on the atomic (Load, Add, Swap, CompareAndSwap:
// Std.acquireSharedPtr), so no proof of these contracts goes through:
// TestSharedAtomic checks that go_verify fails on each, and proves that each
// function does not panic. A Store is a release, and reads after an acquire
// keep their exact model: TestSharedAtomic proves the contracts of Section,
// StoreRead, Loop and LocalAtomic.
package sharedatomic

import "sync/atomic"

// S has an atomic flag that publishes data, a counter, and a pointer to
// another struct with its own flag.
type S struct {
	ready atomic.Bool
	n     atomic.Int64
	x     int64
	data  int64
	in    *Inner
}

// Inner has a flag that publishes z.
type Inner struct {
	ready atomic.Bool
	z     int64
}

// Check is the function of the issue: false in Go.
//
//lean:ensures result
func (s *S) Check() bool {
	if s == nil {
		return true
	}
	a := s.data
	if s.ready.Load() {
		return a == s.data
	}
	return true
}

// AddData reads data before and after an Add: false in Go.
//
//lean:ensures result
func (s *S) AddData() bool {
	if s == nil {
		return true
	}
	a := s.data
	s.n.Add(1)
	return a == s.data
}

// SwapData reads data before and after a Swap: false in Go.
//
//lean:ensures result
func (s *S) SwapData() bool {
	if s == nil {
		return true
	}
	a := s.data
	s.ready.Swap(true)
	return a == s.data
}

// CASData reads data before and after a CompareAndSwap: false in Go.
//
//lean:ensures result
func (s *S) CASData() bool {
	if s == nil {
		return true
	}
	a := s.data
	ok := s.ready.CompareAndSwap(true, false)
	if ok {
		return a == s.data
	}
	return true
}

// FuncData reads data before and after atomic.LoadInt64 of a field: false in
// Go.
//
//lean:ensures result
func (s *S) FuncData() bool {
	if s == nil {
		return true
	}
	a := s.data
	if atomic.LoadInt64(&s.x) > 0 {
		return a == s.data
	}
	return true
}

// Old says that the data after the Load is the data at the call: false in Go.
//
//lean:ensures result == 0 || result == lean_old(s.data)
func (s *S) Old() int64 {
	if s == nil {
		return 0
	}
	if s.ready.Load() {
		return s.data
	}
	return 0
}

// Ready loads the flag.
func (s *S) Ready() bool {
	return s.ready.Load()
}

// ViaCall reads data before and after a call of Ready: false in Go. The Load
// in Ready writes s, so the caller takes the new value back.
//
//lean:ensures result
func (s *S) ViaCall() bool {
	if s == nil {
		return true
	}
	a := s.data
	r := s.Ready()
	return !r || a == s.data
}

// Deep reads z of the inner struct before and after a Load of its flag:
// false in Go.
//
//lean:ensures result
func (s *S) Deep() bool {
	if s == nil || s.in == nil {
		return true
	}
	a := s.in.z
	if s.in.ready.Load() {
		return a == s.in.z
	}
	return true
}

// Elems reads data of an element of a slice before and after a Load of its
// flag: false in Go (the array of a slice is shared).
//
//lean:ensures result
func Elems(xs []S) bool {
	if len(xs) == 0 {
		return true
	}
	a := xs[0].data
	if xs[0].ready.Load() {
		return a == xs[0].data
	}
	return true
}

// Section reads data two times after one Load: true in Go, and proved.
//
//lean:ensures result
func (s *S) Section() bool {
	if s == nil {
		return true
	}
	if s.ready.Load() {
		a := s.data
		b := s.data
		return a == b
	}
	return true
}

// StoreRead writes data, stores the flag and reads data: true in Go (a Store
// is a release, and a write of data by another goroutine at the same time
// would be a data race), and proved.
//
//lean:ensures result == v
func (s *S) StoreRead(v int64) int64 {
	if s == nil {
		return v
	}
	s.data = v
	s.ready.Store(true)
	return s.data
}

// Loop adds one n times: the struct is new at each Add in the loop.
//
//lean:requires s != nil
//lean:ensures s != nil
func (s *S) Loop(n int) {
	//lean:invariant s != nil
	//lean:decreases n
	for n > 0 {
		s.n.Add(1)
		n--
	}
}

// LocalAtomic stores and loads the flag of a local struct, which no other
// goroutine can reach: true in Go, and proved, in GoM.
//
//lean:ensures result
func LocalAtomic(v int64) bool {
	var s S
	s.data = v
	s.ready.Store(true)
	if s.ready.Load() {
		return s.data == v
	}
	return false
}

// Run calls each function on a new *S, with one goroutine, for the
// differential test. A call of a method that loads writes s, so it is a
// statement.
func Run(v int64, flag bool) int64 {
	s := &S{x: v, data: v + 1, in: &Inner{z: v + 2}}
	s.ready.Store(flag)
	s.in.ready.Store(!flag)
	n := int64(0)
	t := s.Check()
	if t {
		n++
	}
	t = s.AddData()
	if t {
		n += 2
	}
	t = s.CASData()
	if t {
		n += 4
	}
	t = s.SwapData()
	if t {
		n += 8
	}
	t = s.FuncData()
	if t {
		n += 16
	}
	o := s.Old()
	n += o
	t = s.ViaCall()
	if t {
		n += 32
	}
	t = s.Deep()
	if t {
		n += 64
	}
	t = s.Section()
	if t {
		n += 128
	}
	w := s.StoreRead(v)
	n += w
	if LocalAtomic(v) {
		n += 256
	}
	xs := make([]S, 2)
	xs[0].data = v
	xs[0].ready.Store(flag)
	if Elems(xs) {
		n += 512
	}
	s.Loop(3)
	c := s.n.Load()
	return n + c
}
