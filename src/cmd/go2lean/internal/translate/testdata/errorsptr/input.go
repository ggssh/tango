package errorsptr

import "errors"

type PtrErr struct{ Code int }

func (p *PtrErr) Error() string { return "ptr" }

type Writes struct{ Code int }

func (w *Writes) Error() string {
	w.Code++
	return "writes"
}

type ListErr struct{ A, B error }

func (e *ListErr) Error() string { return "list" }

func (e *ListErr) Unwrap() []error { return []error{e.A, e.B} }

// The pointer must be &T{…}.
func FromVar(p *PtrErr) error { return p }

func FromNil() error {
	var p *PtrErr
	return p
}

// The target of errors.As gives a copy of the value.
func WriteThrough(err error) {
	var pe *PtrErr
	if errors.As(err, &pe) {
		pe.Code = 1
	}
}

func Copy(err error) int {
	var pe *PtrErr
	if errors.As(err, &pe) {
		q := pe
		return q.Code
	}
	return 0
}

func Address(err error) {
	var pe *PtrErr
	if errors.As(err, &pe) {
		p := &pe.Code
		_ = p
	}
}

func Inc(err error) {
	var pe *PtrErr
	if errors.As(err, &pe) {
		pe.Code++
	}
}

// The methods of an error type must not write the receiver.
func WritesRecv() error { return &Writes{} }

func UseList() error { return &ListErr{} }
