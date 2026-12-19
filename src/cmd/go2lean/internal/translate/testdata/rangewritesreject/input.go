package rangewritesreject

type N struct{ x int }

type In struct{ items []int }

type T struct {
	items []int
	ptrs  []*N
	arr   [2]*N
	in    In
	pin   *In
	m     map[int]int
	last  *N
}

func set1(s []int, v int) {
	s[1] = v
}

func setN(p *N, v int) {
	p.x = v
}

func setM(m map[int]int) {
	m[0] = 1
}

func (t *T) reset() {
	t.items[0] = 0
}

// Issue #131: in Go the loop reads t.items[1] after the call writes it.
func CallWrites(t *T) int {
	s := 0
	for _, v := range t.items {
		set1(t.items, 7)
		s += v
	}
	return s
}

// A write of an element of the field.
func WriteElem(t *T) int {
	s := 0
	for _, v := range t.items {
		t.items[1] = 7
		s += v
	}
	return s
}

// The same in a field of a field, and through a pointer in a field.
func WriteNested(t *T) int {
	s := 0
	for _, v := range t.in.items {
		t.in.items[1] = 7
		s += v
	}
	for _, v := range t.pin.items {
		t.pin.items[1] = 7
		s += v
	}
	return s
}

// A method of the receiver that writes the field.
func MethodWrites(t *T) int {
	s := 0
	for _, v := range t.items {
		t.reset()
		s += v
	}
	return s
}

// Issue #131: in Go the node in t.ptrs changes, and in the model only the
// copy.
func WriteValue(t *T) {
	for _, v := range t.ptrs {
		v.x = 7
	}
}

// The same through a copy of the value.
func WriteCopy(t *T) {
	for _, v := range t.ptrs {
		q := v
		q.x = 7
	}
}

// The same through a call that writes its argument.
func WriteArg(t *T) {
	for _, v := range t.ptrs {
		setN(v, 7)
	}
}

// The same for a parameter, and for an array of pointers, which Go copies
// with the pointers.
func WriteValues(a []*N, t *T) {
	for _, v := range a {
		v.x = 7
	}
	for _, v := range t.arr {
		v.x = 7
	}
}

// A write through the pointers of an array field.
func WriteArrayElem(t *T) int {
	s := 0
	for _, v := range t.arr {
		t.arr[1].x = 7
		s += v.x
	}
	return s
}

// A call that writes the entries of a map: in Go the loop reads them from
// the map.
func MapCall(m map[int]int) int {
	s := 0
	for _, v := range m {
		setM(m)
		s += v
	}
	return s
}

// A store of the value in a function that writes through a pointer.
func Store(t *T) {
	for _, v := range t.ptrs {
		if v.x == 0 {
			t.last = v
		}
	}
}

// A write through the pointer in an element of a slice variable: v is the
// same pointer, so in Go v.x is 9 after the write, and in the model v is a
// copy.
func WriteVarPtr(a []*N) int {
	s := 0
	for i, v := range a {
		if i == 0 {
			a[i].x = 9
		}
		s += v.x
	}
	return s
}
