package closures

import (
	"slices"
	"sort"
)

type P struct {
	Name string
	A    int
}

// A function literal reads a parameter that nothing changes.
func AddAll(a []int, n int) []int {
	return Apply(func(x int) int { return x + n }, a)
}

func Apply(f func(int) int, a []int) []int {
	out := make([]int, len(a))
	//lean:decreases len(a) - i
	for i := 0; i < len(a); i++ {
		out[i] = f(a[i])
	}
	return out
}

// A function literal in a variable, that is called.
func CountAbove(a []int, t int) int {
	above := func(x int) bool { return x > t }
	n := 0
	//lean:decreases len(a) - i
	for i := 0; i < len(a); i++ {
		if above(a[i]) {
			n++
		}
	}
	return n
}

// A loop variable of Go 1.22 is a new variable for each iteration.
func PerIteration(a []int) int {
	n := 0
	//lean:decreases len(a) - i
	for i := 0; i < len(a); i++ {
		g := func() int { return i }
		n += g()
	}
	return n
}

// A function literal that is called at once, with no parameters, and with a
// loop and a return in it.
func Immediate(a []int) int {
	return func() int {
		//lean:decreases len(a) - i
		for i := 0; i < len(a); i++ {
			if a[i] < 0 {
				return i
			}
		}
		return -1
	}()
}

// A function that gives a function.
func Adder(n int) func(int) int { return func(x int) int { return x + n } }

func Double(x int) int { return x + x }

// A named function as a value.
func UseNamed(x int) int { return Apply1(Double, x) }

func Apply1(f func(int) int, x int) int { return f(x) }

// The library functions that take a function.
func SortP(p []P) {
	sort.Slice(p, func(i, j int) bool { return p[i].A < p[j].A })
}

func SortStableP(p []P, desc bool) {
	sort.SliceStable(p, func(i, j int) bool {
		if desc {
			return p[i].A > p[j].A
		}
		return p[i].A < p[j].A
	})
}

func SortInts(a []int) {
	slices.SortFunc(a, func(x, y int) int { return x - y })
}

func Search(a []int, x int) int {
	return sort.Search(len(a), func(i int) bool { return a[i] >= x })
}

func HasNeg(a []int) bool {
	return slices.ContainsFunc(a, func(x int) bool { return x < 0 })
}

func FirstNeg(a []int) int {
	return slices.IndexFunc(a, func(x int) bool { return x < 0 })
}

func Keep(a []int) []int {
	v := slices.Clone(a)
	v = slices.DeleteFunc(v, func(x int) bool { return x < 0 })
	return v
}
