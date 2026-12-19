package appendwrites

import "unicode/utf8"

// AppendKey appends k between quotes, as go-toml's helpers do: each write of
// b is b = append(b, …), and the function returns b (issue #121).
func AppendKey(b []byte, k string) []byte {
	b = append(b, '"')
	b = append(b, k...)
	b = append(b, '"')
	return b
}

// AppendPair calls another append function on its parameter, and appends
// a rune with utf8.AppendRune.
func AppendPair(b []byte, k string, r rune) []byte {
	b = AppendKey(b, k)
	b = append(b, ' ', '=', ' ')
	b = utf8.AppendRune(b, r)
	return b
}

// AppendSigned appends in a branch, and returns an append of p.
func AppendSigned(p []int, x int) []int {
	if x < 0 {
		p = append(p, -1)
		x = -x
	}
	return append(p, x)
}

// AppendAll appends in a loop.
func AppendAll(p []int, xs []int) []int {
	for _, x := range xs {
		if x != 0 {
			p = append(p, x)
		}
	}
	return p
}

// AppendLen reads p after it appends to it.
func AppendLen(p []int) []int {
	p = append(p, len(p))
	p = append(p, p[0]+p[len(p)-1])
	return p
}

// Keys calls the append functions with the result in the same variable.
func Keys(ks []string) []byte {
	var b []byte
	for _, k := range ks {
		b = AppendKey(b, k)
	}
	b = AppendPair(b, "x", 'é')
	return b
}

// Total calls the append functions on a new slice.
func Total() int {
	p := []int{1}
	p = AppendSigned(p, -2)
	p = AppendAll(p, []int{3, 0, 4})
	p = AppendLen(p)
	return len(p) + p[len(p)-1]
}
