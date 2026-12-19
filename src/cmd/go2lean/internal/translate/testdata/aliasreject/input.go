package aliasreject

type N struct {
	Val  int
	Next *N
}

type List struct {
	head *N
}

// RootSet: x gets a new value while p still names it.
func RootSet(a []int) int {
	p := &a[0]
	a = []int{1}
	*p = 2
	return a[0]
}

// Grow: an append to the root may move its elements.
func Grow(a []int) int {
	e := &a[0]
	a = append(a, 1)
	*e = 2
	return a[0]
}

// HeadSet: l.head gets a new node while n still names the old one.
func HeadSet(l *List) int {
	n := l.head
	l.head = &N{}
	n.Val = 7
	return l.head.Val
}

// Returned: the alias escapes the function.
func Returned(a []int) *int {
	p := &a[0]
	*p = 1
	return p
}

// Stored: the alias is kept in a struct.
func Stored(l *List, n *N) {
	m := l.head
	m.Val = 1
	n.Next = m
}

// Closure: the alias is used in a function literal.
func Closure(a []int) func() {
	p := &a[0]
	*p = 1
	return func() { *p = 2 }
}

// Other: a second alias writes the place the first one depends on.
func Other(l *List) int {
	n := l.head
	m := l
	m.head = &N{}
	n.Val = 7
	return l.head.Val
}

// AddrOf: the address of the root is taken while the alias lives.
func AddrOf(a []int) int {
	e := &a[0]
	q := &a
	*q = nil
	*e = 1
	return len(a)
}

// Reassigned: the alias gets a new value.
func Reassigned(a, b []int) int {
	p := &a[0]
	*p = 1
	p = &b[0]
	*p = 2
	return a[0]
}

// RangePart: a range over a part of a slice.
func RangePart(a []int) int {
	w := a[1:]
	w[0] = 1
	s := 0
	for _, v := range w {
		s += v
	}
	return s
}
