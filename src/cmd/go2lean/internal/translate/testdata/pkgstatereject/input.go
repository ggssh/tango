// Package pkgstatereject has the uses of package-level variables that
// change that go2lean rejects (issue #134).
package pkgstatereject

import (
	"strconv"
	"sync"
)

var count int

var cache = map[string]int{}

var names []string

// The types that cannot be a field of the state.
var groups = map[string][]int{}

var ptr *int

var anyv any

var fn func() int

var ch chan int

// A call in the initial value.
var parsed, _ = strconv.Atoi("1")

var other = strconv.Itoa(2)

// A value that reads a variable that changes.
var derived = count + 1

var mu sync.Mutex

func Writes() {
	groups["a"] = nil
	ptr = nil
	anyv = 1
	fn = nil
	ch = nil
	parsed = 2
	other = "x"
}

func Address() *int {
	return &count
}

func RangeAssign(xs []string) {
	for _, names[0] = range xs {
	}
}

func RangeWrites() {
	for k := range cache {
		cache[k+"x"] = 1
	}
}

func fill(s []string) {
	s[0] = "x"
}

func InOut() {
	fill(names)
}

func Clear() {
	clear(cache)
}

func Copy() int {
	c := cache
	c["a"] = 1
	return count
}

func Give() map[string]int {
	return cache
}

func Part() []string {
	return names[1:]
}

func Share(other []string) {
	names = other
}

func bump() int {
	count++
	return count
}

func Order() int {
	return count + bump()
}

func resetCache() int {
	cache = map[string]int{}
	return 0
}

func OrderMap() {
	cache["a"] = resetCache()
}

func OrderOK() int {
	n := bump()
	return n + count
}

func Locked() int {
	mu.Lock()
	defer mu.Unlock()
	return count
}

func helper() {
	mu.Lock()
	mu.Unlock()
}

func ThroughHelper() int {
	helper()
	return count
}

func Lit() func() int {
	return func() int { return count }
}

func Derived() int {
	count = 3
	return derived
}
