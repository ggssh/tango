package rangewrites

type N struct{ x int }

type P struct{ p *N }

type T struct {
	items []int
	ptrs  []*N
	ps    []P
	arr   [2]int
	n     int
	last  int
}

// A write of another field, and a new value of the field itself: Go goes
// on with the old slice, and so does the model.
func OtherField(t *T) int {
	s := 0
	for _, v := range t.items {
		t.n++
		t.items = nil
		s += v
	}
	return s
}

// A slice variable: the model reads it at each pass, so it sees the
// write, as Go does.
func WriteVar(a []int) int {
	s := 0
	for i, v := range a {
		if i == 0 && len(a) > 1 {
			a[1] = 9
		}
		s += v
	}
	return s
}

// A write of the element at the index of the pass: Go has read it, and a
// later pass reads another element.
func Double(t *T) {
	for i, v := range t.items {
		t.items[i] = 2 * v
	}
}

// The same for a field of the element, with no pointer between.
func NewPtr(t *T) {
	for i, v := range t.ps {
		if v.p == nil {
			t.ps[i].p = &N{}
		}
	}
}

// Go copies an array before the loop: the loop does not see the write.
func WriteArray(a [2]int) int {
	s := 0
	for i, v := range a {
		if i == 0 {
			a[1] = 9
		}
		s += v
	}
	return s + a[1]
}

// The same for an array field.
func WriteArrayField(t *T) int {
	s := 0
	for i, v := range t.arr {
		if i == 0 {
			t.arr[1] = 9
		}
		s += v
	}
	return s
}

// Reads through the pointer that is the value, and a call that only reads
// it, in a function that writes no pointer.
func ReadPtrs(t *T) int {
	s := 0
	for _, v := range t.ptrs {
		if v != nil {
			s += v.x + get(v)
		}
	}
	return s
}

func get(p *N) int { return p.x }

// A new value of a field of a struct value: only the copy changes, in Go
// and in the model.
func NewPart(t *T) int {
	s := 0
	for _, v := range t.ps {
		v.p = &N{x: 1}
		s += v.p.x
	}
	return s
}

// A range with no value reads no element: a write through the pointers is
// not an error.
func SetAll(t *T) {
	for i := range t.ptrs {
		if t.ptrs[i] != nil {
			t.ptrs[i].x = 1
		}
	}
}

// A write after the loop, at the index that the loop found.
func SetAfter(t *T) {
	k := -1
	for i, v := range t.ptrs {
		if v != nil && v.x == 0 {
			k = i
		}
	}
	if k >= 0 {
		t.ptrs[k].x = 1
	}
}
