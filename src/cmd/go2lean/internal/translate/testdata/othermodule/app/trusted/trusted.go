// Package trusted is the workaround that the errors of package uses give:
// the body of a function with //lean:trusted is not translated, so it can
// call a package of another module. Its parameters and results have types
// that go2lean translates, and its contract is an assumption that the axiom
// check lists.
package trusted

import "github.com/acme/lib"

// Digit gives the value of a digit, or -1.
//
//lean:trusted
//lean:ensures result >= -1 && result <= 9
func Digit(s string) int { return lib.Parse(s) }

// DigitPlusOne uses the trusted contract.
//
//lean:ensures result >= 0 && result <= 10
func DigitPlusOne(s string) int { return Digit(s) + 1 }
