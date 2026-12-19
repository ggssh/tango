package anyreject

import "fmt"

type Pair struct{ A, B int }

// A struct that holds an any: GoAny has a case for each struct.
type Box struct{ V any }

func Ptr(x any) bool {
	_, ok := x.(*Pair)
	return ok
}

func Slice(x any) bool {
	_, ok := x.([]int)
	return ok
}

// The value of an assertion to an interface of another package.
func Iface(x any) string {
	if s, ok := x.(fmt.Stringer); ok {
		return s.String()
	}
	return ""
}

// The errors of the model can implement the interface.
func Unwrapper(x any) bool {
	_, ok := x.(interface{ Unwrap() error })
	return ok
}

type Shape interface{ Area() int }

type Cm int

func (c Cm) Area() int { return int(c) }

// Cm implements Shape, and Shape has no case for it.
func AsShape(x any) bool {
	_, ok := x.(Shape)
	return ok
}

func PutPtr(p *Pair) any { return p }

func PutSlice(s []int) any { return s }

func PutMap(m map[string]int) any { return m }

func Switch(x any) int {
	switch x.(type) {
	case []int:
		return 1
	case fmt.Stringer:
		return 2
	}
	return 0
}

func SwitchUse(x any) string {
	switch v := x.(type) {
	case fmt.Stringer:
		return v.String()
	}
	return ""
}

func Equal(x, y any) bool { return x == y }

func EqualConst(x any) bool { return x == 5 }

func ErrPtr(err error) bool {
	_, ok := err.(interface{ Timeout() bool })
	return ok
}

// A named type that is not a struct, with an Error method: x.(error) finds
// it in Go, and the model has no error of it.
type Code int

func (c Code) Error() string { return "code" }

func PutCode(c Code) any { return c }
