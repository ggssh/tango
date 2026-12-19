// Package floatstr parses floats, for go2lean issue #60. The model does not
// know the value or the error that strconv.ParseFloat gives: they are
// opaque functions of the string and the bit size, so go2lean run-diff
// cannot compare them with Go, and this package is not in the differential
// test.
package floatstr

import (
	"errors"
	"strconv"
)

// Parse gives the float that s has, and whether s is a number.
//
//lean:ensures true
func Parse(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ParseOr gives the float that s has, or def.
//
//lean:ensures true
func ParseOr(s string, def float32) float32 {
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return def
	}
	return float32(v)
}

// ErrNotNumber is the error of Check.
var ErrNotNumber = errors.New("not a number")

// Check gives ErrNotNumber if s is not a float.
//
//lean:ensures result == nil || errors.Is(result, ErrNotNumber)
func Check(s string) error {
	if _, err := strconv.ParseFloat(s, 64); err != nil {
		return ErrNotNumber
	}
	return nil
}
