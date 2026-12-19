package appendspreadreject

type N struct {
	v int
}

// Other appends to a different slice: c can share the memory of a.
func Other(b []int) []int {
	a := make([]int, 1, 10)
	var c []int
	c = append(a, b...)
	a[0] = 5
	return c
}

// Param appends to a slice parameter that it does not return: the append
// can write the memory of the caller's slice. (An append function that
// returns the parameter translates: issue #121.)
func Param(a, b []int) int {
	a = append(a, b...)
	return len(a)
}

// Ptrs copies pointers: a and b then have the same nodes.
func Ptrs(b []*N) int {
	a := []*N{}
	a = append(a, b...)
	a[0].v = 7
	return b[0].v
}

// Self copies pointers within one slice.
func Self() int {
	a := []*N{&N{v: 1}}
	a = append(a, a...)
	a[0].v = 7
	return a[1].v
}

// Grow appends to a slice that a copy can see.
func Grow() int {
	a := make([]int, 1, 10)
	c := a
	a = append(a, c...)
	c = append(c, 9)
	return a[1]
}

// PartLive appends a part of a by a name that is used after: an append to
// b writes the memory of a in Go.
func PartLive() int {
	a := make([]int, 2, 10)
	b := a[:1]
	a = append(a, b...)
	b = append(b, 9)
	return a[1]
}
