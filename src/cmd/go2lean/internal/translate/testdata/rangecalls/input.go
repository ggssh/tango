package rangecalls

import "strings"

type T struct {
	items []int
	m     map[string]int
	n     int
}

func (t *T) Items() []int { return t.items }

func evens(n int) []int {
	var out []int
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		out = append(out, 2*i)
	}
	return out
}

func pair(a, b int) [2]int { return [2]int{a, b} }

func (t *T) Counts() map[string]int { return t.m }

func name(s string) string { return strings.ToUpper(s) }

// Range over the result of a call: Go calls evens one time, before the
// loop.
func SumEvens(n int) int {
	s := 0
	for _, v := range evens(n) {
		s += v
	}
	return s
}

// The index only, and the result of a method that shares the memory of
// the receiver: the body writes other memory.
func CountItems(t *T) int {
	c := 0
	for i := range t.Items() {
		c += i
		t.n++
	}
	return c
}

// An array that a call gives, and a library call.
func Fields(s string, a, b int) int {
	n := 0
	for _, x := range pair(a, b) {
		n += x
	}
	for _, f := range strings.Fields(s) {
		n += len(f)
	}
	return n
}

// A map and a string that a call gives.
func Total(t *T, s string) int {
	n := 0
	for _, v := range t.Counts() {
		n += v
	}
	for i, r := range name(s) {
		n += i + int(r)
	}
	return n
}

// A part of the result of a call.
func Tail(t *T) int {
	s := 0
	for _, v := range t.Items()[1:] {
		s += v
	}
	return s
}
