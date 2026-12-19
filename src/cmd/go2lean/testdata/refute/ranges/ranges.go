// Package ranges has contracts that are false for some inputs, for the
// tests of go2lean refute.
package ranges

// Mid is the middle of lo and hi. The contract is false: lo + hi wraps
// when both are large.
//
//lean:requires lo <= hi
//lean:ensures lo <= result && result <= hi
func Mid(lo, hi int) int {
	return (lo + hi) / 2
}

// Span is a range of integers.
type Span struct {
	Lo, Hi int
	Name   string
}

// Len is the number of integers in s. The contract forgets a span with
// Lo > Hi.
//
//lean:ensures result >= 0
func (s Span) Len() int {
	if s.Hi-s.Lo < 0 && s.Name == "" {
		return 0
	}
	return s.Hi - s.Lo
}

// Level is a level of 0 to 2.
type Level uint8

// Name gives the name of a level. It panics for a level above 2.
//
//lean:ensures len(result) > 0
func Name(l Level) string {
	names := []string{"low", "mid", "high"}
	return names[l]
}

// Total is the sum of the counts of the keys. The contract forgets
// negative counts.
//
//lean:ensures result >= 0
func Total(counts map[string]int, keys ...string) int {
	t := 0
	for _, k := range keys {
		t += counts[k]
	}
	return t
}

// Last is the last element of xs. It panics for no elements, and the
// contract permits it.
//
//lean:may_panic
//lean:ensures result >= 0
func Last(xs []int) int {
	return xs[len(xs)-1]
}
