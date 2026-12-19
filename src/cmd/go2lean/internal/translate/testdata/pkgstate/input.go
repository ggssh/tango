// Package pkgstate has package-level variables that change (issue #134):
// each form of a read and a write, contracts with old(…), loops and the
// default frame.
package pkgstate

import (
	"errors"
	"os"
)

var count int

var total, steps = 10, 0

var names []string

var cache = make(map[string]int)

var grid [4]int

type stats struct {
	N    int
	Last string
	seen map[string]bool
}

var st = stats{seen: map[string]bool{}}

var lastErr error

var ready bool

var table = map[string]int{"a": 1}

func init() {
	table["b"] = 2
	count = len(table)
}

// Inc adds one.
//
//lean:requires count < 1000
//lean:ensures count == old(count)+1
func Inc() {
	count++
}

// Add adds n to total, and counts the step.
//
//lean:requires 0 <= n && n < 100 && total < 1000000 && steps < 1000000
//lean:ensures total == old(total)+n && steps == old(steps)+1
func Add(n int) {
	total += n
	steps = steps + 1
}

// Swap swaps total and steps.
func Swap() {
	total, steps = steps, total
}

// Record appends a name and counts it in the cache and in st.
func Record(name string) {
	names = append(names, name)
	cache[name]++
	st.N++
	st.Last = name
	st.seen[name] = true
	grid[len(name)%4] += 1
}

// RecordAll appends names.
func RecordAll(more []string) {
	names = append(names, more...)
}

// Drop deletes a name from the cache.
func Drop(name string) {
	delete(cache, name)
	delete(st.seen, name)
}

// Reset gives the cache and the names new memory.
//
//lean:ensures len(names) == 0
func Reset() {
	cache = map[string]int{}
	names = nil
	grid = [4]int{}
	st = stats{seen: make(map[string]bool)}
}

// Lookup reads the cache.
func Lookup(name string) (int, bool) {
	v, ok := cache[name]
	return v, ok
}

// Fail records an error.
func Fail(msg string) error {
	lastErr = errors.New(msg)
	return lastErr
}

// Sum reads the cache in a range.
func Sum() int {
	s := 0
	for _, v := range cache {
		s += v
	}
	return s + len(names) + grid[0] + st.N
}

// CountTo counts up to 10 in a loop whose condition reads count.
//
//lean:requires 0 <= count
//lean:ensures count == 10 || old(count) > 10
func CountTo() {
	//lean:invariant 0 <= count && (count <= 10 || count == old(count))
	//lean:decreases 10 - count
	for count < 10 {
		count++
	}
}

// Twice calls Inc twice: Inc changes only count.
//
//lean:requires count < 100
//lean:ensures count == old(count)+2 && total == old(total)
func Twice() {
	Inc()
	Inc()
}

// Home reads an input and sets ready.
func Home() string {
	ready = true
	return os.Getenv("HOME")
}

// Pure does not use the state: it stays in GoM.
func Pure(x int) int {
	return x + 1
}

// Table reads the table that init filled and that SetTable changes.
func Table(k string) int {
	return table[k]
}

// SetTable changes the table.
func SetTable(k string, v int) {
	table[k] = v
}
