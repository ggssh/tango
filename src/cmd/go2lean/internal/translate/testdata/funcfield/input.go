package funcfield

// Struct fields of a function type (issue #91).

// Op has a function: the struct derives no Repr and no DecidableEq.
type Op struct {
	Name  string
	Apply func(int) int
}

// Pipeline holds an Op, so it derives neither either.
type Pipeline struct {
	First Op
	Steps []Op
	Count int
}

// Handler has a function with no parameters and one with two results.
type Handler struct {
	Run   func() int
	Split func(int) (int, int)
}

// Counter has methods with a value receiver, used as method values.
type Counter struct {
	Base  int
	Items []int
}

func (c Counter) Add(x int) int { return c.Base + x }

func (c Counter) Total() int {
	n := c.Base
	for _, v := range c.Items {
		n += v
	}
	return n
}

// Box holds an Op behind a pointer.
type Box struct {
	op Op
}

func double(x int) int { return x * 2 }

func halves(x int) (int, int) { return x / 2, x - x/2 }

// A named function in a composite literal.
func Named() Op {
	return Op{Name: "double", Apply: double}
}

// A function literal in a literal without keys.
func Unkeyed(n int) int {
	o := Op{"add", func(x int) int { return x + n }}
	return o.Apply(1)
}

// An assignment to the field of a local.
func Assign(n int) int {
	var o Op
	o.Apply = func(x int) int { return x * n }
	return o.Apply(3)
}

// A call of the field of a parameter.
func Call(o Op, x int) int {
	return o.Apply(x)
}

// Two calls, one inside the other.
func Twice(o Op, x int) int {
	return o.Apply(o.Apply(x))
}

// A field of a field, and a field of an element.
func Nested(p Pipeline) int {
	x := p.First.Apply(p.Count)
	for _, s := range p.Steps {
		x = s.Apply(x)
	}
	if len(p.Steps) > 0 {
		x = p.Steps[0].Apply(x)
	}
	return x
}

// Through a pointer.
func ViaPtr(b *Box, x int) int {
	return b.op.Apply(x)
}

// A store through a pointer: a function that holds no memory of the caller.
func SetDouble(b *Box) {
	b.op = Op{Name: "double", Apply: double}
}

// A store of a function parameter: the caller checks what it gives.
func SetApply(b *Box, f func(int) int) {
	b.op.Apply = f
}

// The caller gives a function that holds an int.
func UseSet(k int) int {
	b := &Box{}
	SetApply(b, func(x int) int { return x + k })
	return b.op.Apply(1)
}

// A struct passed by value, and copied.
func Copy(o Op) int {
	c := o
	c.Name = "copy"
	return c.Apply(1) + o.Apply(2)
}

// A function with no parameters and one with two results.
func Handlers(n int) int {
	h := Handler{Run: func() int { return n }, Split: halves}
	a, b := h.Split(h.Run())
	return a * b
}

// Method values with a value receiver.
func Methods(c Counter) int {
	o := Op{Name: "add", Apply: c.Add}
	h := Handler{Run: c.Total}
	return o.Apply(1) + h.Run()
}

// A method value of a pointer: Go copies *p when it is made.
func MethodOfPtr(p *Counter) int {
	o := Op{Apply: p.Add}
	return o.Apply(1)
}

// The zero value: calling it panics, as in Go.
func NilCall(x int) int {
	var o Op
	return o.Apply(x)
}

// A nil in the literal.
func NilField() int {
	o := Op{Name: "none", Apply: nil}
	return o.Apply(1)
}

// A result with an Op, made from new values.
func Make(k int) Op {
	return Op{Name: "k", Apply: func(x int) int { return x * k }}
}

// The caller uses the result.
func UseMake() int {
	o := Make(3)
	return o.Apply(4)
}
