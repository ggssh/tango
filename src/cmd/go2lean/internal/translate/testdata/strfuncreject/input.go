package strfuncreject

import "strings"

// A function literal that changes a variable of the code around it.
func Count(s string) (string, int) {
	n := 0
	t := strings.Map(func(r rune) rune { n++; return r }, s)
	return t, n
}

// The function is the variable that the code changes after it.
func Late(s string) int {
	k := 'a'
	f := func(r rune) bool { return r == k }
	k = 'b'
	return strings.IndexFunc(s, f)
}
