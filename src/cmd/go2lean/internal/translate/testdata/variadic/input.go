package variadic

// Sum adds its arguments.
//
//lean:ensures true
func Sum(xs ...int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

// Count gives the number of its arguments after the first.
func Count(sep string, parts ...string) int {
	return len(parts) + len(sep) - len(sep)
}

// Last gives its last argument, or d.
func Last[T any](d T, xs ...T) T {
	if len(xs) == 0 {
		return d
	}
	return xs[len(xs)-1]
}

// Max gives the largest of its arguments, or zero.
func Max[T int | int64](xs ...T) T {
	var m T
	for _, x := range xs {
		m = x
	}
	return m
}

// Calls passes separate arguments, no arguments and a slice.
func Calls(a []int) int {
	return Sum(1, 2, 3) + Sum() + Sum(a...) + Count(",", "a", "b") + Count(",")
}

// Generic calls the generic functions.
func Generic(a []string) int64 {
	if Last("", a...) == Last("x", "y", "z") {
		return 0
	}
	return Last[int64](0) + Max[int64](1, 2) + Max(int64(3))
}

// Zero writes zero to each of its arguments.
func Zero(xs ...int) {
	//lean:decreases len(xs) - i
	for i := 0; i < len(xs); i++ {
		xs[i] = 0
	}
}

// ZeroAll passes its slice, which Zero writes, and then separate values,
// which Go puts in a new slice: the caller does not see that Zero writes it.
func ZeroAll(a []int, x int) int {
	Zero(a...)
	Zero(x, x)
	return Sum(a...) + x
}

// Push gives its arguments and a zero.
func Push(xs ...int) []int {
	return append(xs, 0)
}

// Pushes calls an append function on its ... parameter.
func Pushes(a []int) int {
	a = Push(a...)
	b := Push(1, 2)
	return len(a) + len(b)
}

type Acc struct{ n int }

// Add adds its arguments to the total.
func (a Acc) Add(xs ...int) Acc {
	return Acc{n: a.n + Sum(xs...)}
}

// Method calls a variadic method.
func Method() int {
	return Acc{}.Add(1, 2).n
}

type Adder interface{ Add(xs ...int) Acc }

// Iface calls a variadic method of an interface.
func Iface(a Adder) int {
	return a.Add(4, 5).n
}

// Values uses variadic functions as values and a variadic literal.
func Values() int {
	f := Sum
	g := func(prefix int, xs ...int) int { return prefix + len(xs) }
	return f(1, 2) + f() + g(1, 2, 3) + g(0)
}

// Param calls a parameter of a variadic function type.
func Param(f func(...int) int, a []int) int {
	return f(1, 2) + f(a...)
}

// UseParam passes a variadic function as a value.
func UseParam() int {
	return Param(Sum, nil)
}
