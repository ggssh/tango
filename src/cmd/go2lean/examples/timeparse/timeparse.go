// Package timeparse has time.Parse and time.ParseDuration, for go2lean issue #60. The
// model does not parse: the value and the error are opaque, so a proof shows that the
// code does not panic and uses the result when there is no error. The differential test
// does not run this package.
package timeparse

import "time"

// Deadline parses an RFC 3339 text and gives its Unix time, or 0 if the text is not valid.
//
//lean:ensures true
func Deadline(s string) int64 {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return 0
	}
	return t.Unix()
}

// Timeout parses a duration such as "1m30s", or gives the default if the text is not valid.
//
//lean:ensures true
func Timeout(s string, def time.Duration) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

// Span gives the time between two dates of the form 2006-01-02.
//
//lean:ensures true
func Span(from, to string) (time.Duration, error) {
	a, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return 0, err
	}
	return b.Sub(a), nil
}

// Rounded parses a duration and rounds it to the minute.
//
//lean:ensures true
func Rounded(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0
	}
	return d.Round(time.Minute)
}
