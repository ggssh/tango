package namedfunc

// A named type of a function: its values, nil, calls, conversions and methods.
type Op func(int) int

type Pred func(string) bool

// Apply calls the function.
func (o Op) Apply(x int) int { return o(x) }

// Twice applies the function two times.
func (o Op) Twice(x int) int { return o(o(x)) }

func double(x int) int { return x * 2 }

func Double() Op { return double }

func Inc() Op { return func(x int) int { return x + 1 } }

func Conv(f func(int) int) Op { return Op(f) }

func Unwrap(o Op) func(int) int { return o }

func Nil() Op { return nil }

func Run(x int) int {
	var o Op = double
	return o.Apply(x) + Op(double).Twice(x) + Inc()(x)
}

func Count(p Pred, xs []string) int {
	n := 0
	for _, x := range xs {
		if p(x) {
			n++
		}
	}
	return n
}

type Ops struct {
	Op Op
}

func (s Ops) Run(x int) int { return s.Op(x) }

// A method value of a named type of a function.
func MV(o Op) func(int) int { return o.Apply }

// More than one parameter and result, and no parameter.
type Pair func(int, string) (int, bool)

func CallPair(p Pair) int {
	n, ok := p(1, "a")
	if ok {
		return n
	}
	return 0
}

func Compose(a, b Op) Op {
	return func(x int) int { return b(a(x)) }
}

type Thunk func() int

func (t Thunk) Get() int { return t() }

func K() Thunk { return func() int { return 7 } }
