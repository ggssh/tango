package switchcalls

import "strings"

func pos(x int) bool { return x > 0 }

func at(a []int, i int) int { return a[i] }

// A call in a case of a switch with no tag. Go checks the cases from the
// top, and stops at the first that matches: at(a, x) runs only if x <= 0.
func Classify(x int, a []int) int {
	switch {
	case pos(x):
		return 1
	case at(a, -x) > 2:
		return 2
	}
	return 0
}

// A call in a case of a switch with a tag, and two calls in one case: Go
// calls at(a, 1) only if at(a, 0) is not x.
func Match(x int, a []int) int {
	switch x {
	case at(a, 0), at(a, 1):
		return 1
	case 3:
		return 2
	}
	return 0
}

// An index in the second expression of a case can panic: Go reads a[5]
// only if a[0] is not x.
func Index(x int, a []int) int {
	switch x {
	case a[0], a[5]:
		return 1
	}
	return 0
}

// Three expressions with calls, a default, and a call of the library.
func Prefix(s string) int {
	n := 0
	switch {
	case strings.HasPrefix(s, "a"), strings.HasPrefix(s, "b"), strings.HasSuffix(s, "c"):
		n = 1
	case len(s) > 3:
		n = 2
	default:
		n = 3
	}
	return n
}
