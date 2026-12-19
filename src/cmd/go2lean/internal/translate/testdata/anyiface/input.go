package anyiface

import (
	"errors"
	"fmt"
)

// Assertions and cases of an interface on an any: the cases of GoAny whose
// type implements it.

type Shape interface{ Area() int }

type Sq struct{ S int }

func (s Sq) Area() int { return s.S * s.S }

type Rect struct{ W, H int }

func (r Rect) Area() int { return r.W * r.H }

func (r Rect) String() string { return "rect" }

// Pt does not implement Shape.
type Pt struct{ X, Y int }

type Name string

func (n Name) String() string { return string(n) }

// An interface of the package: the value is a case of Shape.
func AreaOf(x any) int {
	if s, ok := x.(Shape); ok {
		return s.Area()
	}
	return -1
}

func MustArea(x any) int { return x.(Shape).Area() }

func Kind(x any) int {
	switch v := x.(type) {
	case nil:
		return 0
	case Shape:
		return v.Area()
	case fmt.Stringer:
		return 2
	case error:
		return 3
	}
	return 4
}

// An interface of another package, and an interface literal: the value is
// not used.
func IsStringer(x any) bool {
	_, ok := x.(fmt.Stringer)
	return ok
}

func HasArea(x any) bool {
	_, ok := x.(interface{ Area() int })
	return ok
}

// interface{ Error() string } is implemented by each error.
func IsErrorLike(x any) bool {
	_, ok := x.(interface{ Error() string })
	return ok
}

func Both(x any) int {
	switch x.(type) {
	case fmt.Stringer, Shape:
		return 1
	}
	return 0
}

func Mk(i int) any {
	switch i {
	case 0:
		return Sq{S: 2}
	case 1:
		return Rect{W: 2, H: 3}
	case 2:
		return Name("a")
	case 3:
		return errors.New("e")
	case 4:
		return Pt{}
	}
	return nil
}
