package anytypes

import "errors"

type Kind uint8

type Point struct{ X, Y int }

type CodeErr struct{ Code int }

func (e CodeErr) Error() string { return "code" }

var ErrOther = errors.New("other")

func Describe(x any) int {
	switch v := x.(type) {
	case nil:
		return -1
	case int:
		return v
	case string:
		return len(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case Point:
		return v.X + v.Y
	case Kind:
		return int(v)
	case error:
		return 100
	case int8, int16:
		return 7
	default:
		return -2
	}
}

func AsInt(x any) (int, bool) {
	n, ok := x.(int)
	return n, ok
}

func MustString(x any) string {
	return x.(string)
}

func Box(i int, s string, p Point, k Kind) []any {
	return []any{i, s, p, k, nil, true}
}

func Wrap(e error) any { return e }

func Code(err error) int {
	if ce, ok := err.(CodeErr); ok {
		return ce.Code
	}
	return 0
}

func Classify(err error) int {
	switch e := err.(type) {
	case nil:
		return 0
	case CodeErr:
		return e.Code
	default:
		return -1
	}
}

func IsNil(x any) bool  { return x == nil }
func NotNil(x any) bool { return x != nil }

func ErrOf(x any) error {
	if e, ok := x.(error); ok {
		return e
	}
	return nil
}

func Conv(x int) any { return any(x) }

type PtrErr struct{ Code int }

func (e *PtrErr) Error() string { return "ptr" }

func MakeP(c int) error { return &PtrErr{c} }

func PCode(err error) int {
	if pe, ok := err.(*PtrErr); ok {
		return pe.Code
	}
	return 0
}

func PSwitch(err error) int {
	switch e := err.(type) {
	case *PtrErr:
		return e.Code
	case CodeErr:
		return -e.Code
	}
	return 0
}

func PAny(x any) bool {
	_, ok := x.(*PtrErr)
	return ok
}

func Both(x any) int {
	switch x.(type) {
	case CodeErr, error:
		return 1
	}
	return 0
}
