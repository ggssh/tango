package aliasok

import (
	"sort"
	"strings"
)

type N struct {
	Val  int
	Next *N
}

type List struct {
	head *N
	size int
}

type P struct {
	x, y  int
	items []int
}

func (p *P) Inc() { p.x++ }

// Local: p is the place x. A write to x is seen through p.
func Local() int {
	x := P{x: 1}
	p := &x
	p.x = 5
	x.y = 7
	return p.x + p.y
}

// Field: p is the place s.n of a pointer parameter.
func Field(s *List) int {
	p := &s.size
	*p = 3
	*p += 1
	return s.size
}

// Elem: e is the place a[i0]; a new value of i does not move it.
func Elem(a []P, i int) int {
	e := &a[i]
	i = 0
	e.x = 9
	e.items = nil
	return a[1].x + e.x
}

// Method: a method with a pointer receiver on the alias writes the place.
func Method(a []P) int {
	e := &a[0]
	e.Inc()
	return a[0].x
}

// Head: n is the place l.head, a pointer value.
func Head(l *List) int {
	n := l.head
	if n == nil {
		return 0
	}
	n.Val = 3
	return l.head.Val
}

// Copy: q is the place p.
func Copy(p *N) int {
	q := p
	q.Val = 4
	return p.Val
}

// Window: w is the place a[i0:j0], written in place.
func Window(a []int, i, j int) int {
	w := a[i:j]
	w[0] = 4
	s := 0
	//lean:decreases j - i - k
	for k := 0; k < len(w); k++ {
		s += w[k]
	}
	return s + a[i]
}

// SortTail: an alias of a part as the argument of a call that writes it.
func SortTail(a []int) int {
	b := a[1:]
	sort.Ints(b)
	return a[1]
}

func sum(s []int) int {
	n := 0
	for _, x := range s {
		n += x
	}
	return n
}

// ReadTail: an alias of a part as the argument of a call that only reads it.
func ReadTail(a []int) int {
	b := a[1:]
	b[0] = 2
	return sum(b)
}

// InIf: an alias in the init statement of an if statement.
func InIf(l *List) int {
	if n := l.head; n != nil {
		n.Val = 1
	}
	return l.size
}

// Views: a part of a slice that is used at once, in a function that writes
// a slice.
func Views(a []int, bs []byte, parts []string) (int, string, string) {
	a[0] = len(a[1:])
	return a[1:][0], string(bs[1:]), strings.Join(parts[1:], ",")
}
