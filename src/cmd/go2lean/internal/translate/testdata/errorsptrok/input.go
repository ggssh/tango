package errorsptrok

import (
	"errors"
	"io"
	"os"
	"strconv"
)

type PtrErr struct {
	Code int
	Err  error
}

func (p *PtrErr) Error() string { return "ptr" }

func (p *PtrErr) Unwrap() error { return p.Err }

func New(code int) error { return &PtrErr{Code: code, Err: io.EOF} }

func Code(err error) int {
	var pe *PtrErr
	if errors.As(err, &pe) {
		return pe.Code
	}
	return -1
}

func Missing(err error) bool {
	var pe *PtrErr
	errors.As(err, &pe)
	return pe == nil
}

func Num(err error) string {
	var ne *strconv.NumError
	if errors.As(err, &ne) {
		return ne.Num + ne.Func
	}
	return ""
}

func Sentinels(err error) bool {
	return err == io.EOF || errors.Is(err, os.ErrNotExist) || errors.Is(err, io.ErrUnexpectedEOF)
}
