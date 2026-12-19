package lockguard

import "sync"

// mu is a package-level mutex: go2lean does not know what it guards.
var mu sync.Mutex

type Box struct {
	mu sync.Mutex
	pm *sync.Mutex
	n  int
}

var global = Box{n: 1}

// Global locks a package-level mutex and reads through a pointer: an error.
func Global(b *Box) int {
	mu.Lock()
	defer mu.Unlock()
	return b.n
}

// Param locks a mutex behind a *sync.Mutex and reads a slice: an error.
func Param(m *sync.Mutex, xs []int) int {
	m.Lock()
	defer m.Unlock()
	return len(xs)
}

// PtrField locks a *sync.Mutex field, which can guard any memory: an error.
func (b *Box) PtrField() int {
	b.pm.Lock()
	defer b.pm.Unlock()
	return b.n
}

// GlobalField locks the mutex of a package-level struct: an error, as Global.
func GlobalField(b *Box) int {
	global.mu.Lock()
	defer global.mu.Unlock()
	return b.n
}

// Deferred locks in a deferred call: an error.
func (b *Box) Deferred() {
	b.mu.Lock()
	b.mu.Unlock()
	defer b.mu.Lock()
}

// Literal locks in a function literal, which cannot read an input: an error.
func (b *Box) Literal() int {
	f := func() int {
		b.mu.Lock()
		n := b.n
		b.mu.Unlock()
		return n
	}
	return f()
}

// Values has no parameter that reaches shared memory: no error.
func Values(x int, m *sync.Mutex) int {
	mu.Lock()
	defer mu.Unlock()
	m.Lock()
	defer m.Unlock()
	return x
}
