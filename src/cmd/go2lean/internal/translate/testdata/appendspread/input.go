package appendspread

// Cat appends the elements of b to a local copy of a new slice.
func Cat(b []int) []int {
	a := []int{1, 2}
	a = append(a, b...)
	return a
}

// Twice appends a slice to itself: b is read before the write.
func Twice() []int {
	a := []int{1, 2, 3}
	a = append(a, a...)
	return a
}

// Part appends a part of the slice to itself.
func Part() []int {
	a := []int{1, 2, 3}
	a = append(a, a[1:]...)
	return a
}

// Bytes appends the bytes of a string.
func Bytes(s string) []byte {
	p := []byte("go")
	p = append(p, s...)
	p = append(p, "!"...)
	return p
}

type Buf struct {
	items []int
}

// Field appends to a field.
func (b *Buf) Field(xs []int) {
	b.items = append(b.items, xs...)
}

// Add is an append function for p.
func Add(p []int, xs ...int) []int {
	return append(p, xs...)
}

// AddStr is an append function for p with a string.
func AddStr(p []byte, s string) []byte {
	return append(p, s...)
}

// Use calls the append functions.
func Use() int {
	q := []int{1}
	q = Add(q, 2, 3)
	q = Add(q, q...)
	r := []byte{}
	r = AddStr(r, "ab")
	return len(q) + len(r)
}

// Copy appends, then writes b: a has its own copy of the elements.
func Copy(b []int) int {
	a := []int{0}
	a = append(a, b...)
	b[0] = 9
	return a[1]
}

// Order appends values that read a: Go reads them before the append.
func Order() []int {
	a := []int{1}
	a = append(a, 1, len(a))
	return a
}

// Named appends a part of a by a name that is not used after.
func Named() []int {
	a := []int{1, 2, 3}
	b := a[:2]
	a = append(a, b...)
	return a
}
