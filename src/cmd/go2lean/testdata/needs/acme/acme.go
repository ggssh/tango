// Package acme uses a package of another module, which go2lean does not
// translate: go2lean needs lists each use under its own heading.
package acme

import "github.com/acme/lib"

// Digit calls a function of the other module.
func Digit(s string) int { return lib.Parse(s) + lib.Parse(s) }

// X has a parameter of a type of the other module.
func X(p lib.Point) int { return p.X }
