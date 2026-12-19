package errorsmissing

import "errors"

var ErrX = errors.New("x")

type PtrErr struct{ Code int }

func (p *PtrErr) Error() string { return "ptr" }

type IsErr struct{ Code int }

func (e IsErr) Error() string { return "is" }

func (e IsErr) Is(target error) bool { return true }

type SliceErr struct{ Codes []int }

func (e SliceErr) Error() string { return "slice" }

type KeyErr struct{ Err error }

func (e KeyErr) Error() string { return "key" }

func NewTarget(err error) bool { return errors.Is(err, errors.New("x")) }

func AsError(err error) bool {
	var e error
	return errors.As(err, &e)
}

func AsInAnd(err error, b bool) bool {
	var k KeyErr
	return b && errors.As(err, &k)
}

func Ptr(p *PtrErr) error { return p }

func Is() error { return IsErr{Code: 1} }

func Slice() error { return SliceErr{} }

func Compare(a, b KeyErr) bool { return a == b }

func Two(a, b error) bool { return a == b || a == ErrX }
