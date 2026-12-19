package namedconv

import "strings"

// Conversions between a named type and its underlying basic type in a
// contract (issue #113): string(p) and Progress(s) for `type Progress
// string`, and the same for bool and the integer types. A named type that
// is not a struct is an abbrev of its underlying type, so the conversion is
// the identity.

// Progress is as in argo-workflows: N/M.
type Progress string

// HealthStatusCode is as in argo-cd.
type HealthStatusCode string

const (
	HealthStatusHealthy  HealthStatusCode = "Healthy"
	HealthStatusDegraded HealthStatusCode = "Degraded"
)

type Flag bool

type Code int32

type Wide int64

//lean:ensures string(result) == s
func ParseProgress(s string) Progress {
	return Progress(s)
}

//lean:ensures result == Progress(s) && (result != Progress("") ==> len(string(result)) > 0)
func FromString(s string) Progress {
	return Progress(s)
}

//lean:ensures result == strings.Contains(string(p), "/")
func HasSlash(p Progress) bool {
	return strings.Contains(string(p), "/")
}

//lean:ensures result == (c == HealthStatusCode("Healthy"))
func IsHealthy(c HealthStatusCode) bool {
	return c == HealthStatusHealthy
}

// A conversion between two named types of string.
//
//lean:ensures HealthStatusCode(string(p)) == result
func Code2(p Progress) HealthStatusCode {
	return HealthStatusCode(string(p))
}

//lean:ensures bool(result) == b && Flag(b) == result
func ToFlag(b bool) Flag {
	return Flag(b)
}

//lean:ensures int32(result) == c && int64(result) == int64(c)
func ToCode(c int32) Code {
	return Code(c)
}

// Code to Wide holds each value.
//
//lean:ensures Wide(c) == result
func Widen(c Code) Wide {
	return Wide(c)
}
