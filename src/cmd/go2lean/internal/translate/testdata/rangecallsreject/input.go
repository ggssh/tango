package rangecallsreject

import "iter"

type T struct {
	items []int
	ptrs  []*N
	m     map[string]int
}

type N struct{ x int }

func (t *T) Items() []int { return t.items }

func (t *T) Ptrs() []*N { return t.ptrs }

func (t *T) Counts() map[string]int { return t.m }

func same(a []int) []int { return a }

// In Go the loop reads t.items[1] after the write.
func WriteField(t *T) int {
	s := 0
	for i, v := range t.Items() {
		if i == 0 {
			t.items[1] = 9
		}
		s += v
	}
	return s
}

// The same, through the argument of a function that gives it back.
func WriteArg(a []int) int {
	s := 0
	for _, v := range same(a) {
		a[len(a)-1] = 0
		s += v
	}
	return s
}

// The same, through a local copy of the field.
func WriteCopy(t *T) int {
	b := t.items
	s := 0
	for _, v := range same(b) {
		t.items[0] = 5
		s += v
	}
	return s
}

// A delete in a map that the result shares.
func DeleteEntry(t *T) int {
	n := 0
	for k, v := range t.Counts() {
		delete(t.m, k+"x")
		n += v
	}
	return n
}

// A write through an element that shares memory with the receiver.
func WriteElem(t *T) int {
	n := 0
	for _, p := range t.Ptrs() {
		p.x = 1
		n++
	}
	return n
}

// A copy of an element that shares memory with the receiver, and a write
// through the copy.
func CopyElem(t *T) int {
	n := 0
	for _, p := range t.Ptrs() {
		q := p
		q.x = 2
		n++
	}
	return n
}

// A method of the element that writes it.
func (n *N) set(x int) { n.x = x }

func MethodElem(t *T) int {
	n := 0
	for _, p := range t.Ptrs() {
		p.set(3)
		n++
	}
	return n
}

// Range over a function (Go 1.23).
func Seq(seq iter.Seq[int]) int {
	n := 0
	for v := range seq {
		n += v
	}
	return n
}

func Seq2(seq iter.Seq2[int, string]) int {
	n := 0
	for k, v := range seq {
		n += k + len(v)
	}
	return n
}

func Pull(f func(func() bool)) int {
	n := 0
	for range f {
		n++
	}
	return n
}

// A part of the result is the same memory.
func WritePart(t *T) int {
	s := 0
	for _, v := range t.Items()[1:] {
		t.items[2] = 9
		s += v
	}
	return s
}

// A call in an index of a range expression that is not a call.
func IndexCall(t *T, a [][]int) int {
	s := 0
	for _, v := range a[len(t.Items())] {
		s += v
	}
	return s
}
