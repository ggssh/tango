// Package nomodeltrusted is the workaround that the errors of nomodelpkg
// give: the body of a function with //lean:trusted is not translated, so it
// can use a package with no model. Its parameters and results have types
// that go2lean translates, and its contract is an assumption that the axiom
// check lists.
package nomodeltrusted

import (
	"encoding/csv"
	"strings"
)

// Fields gives the number of fields of the first record of s.
//
//lean:trusted
//lean:ensures result >= 0
func Fields(s string) int {
	r := csv.NewReader(strings.NewReader(s))
	rec, err := r.Read()
	if err != nil {
		return 0
	}
	return len(rec)
}

// FieldsPlusOne uses the trusted contract.
//
//lean:ensures result >= 1
func FieldsPlusOne(s string) int {
	n := Fields(s)
	if n > 1000 {
		return 1
	}
	return n + 1
}
