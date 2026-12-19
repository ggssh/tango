// Package uses uses a package of another module. go2lean does not translate
// code from other modules, so each use is an error that says what to do.
package uses

import "github.com/acme/lib"

// Digit calls a function of the other module.
func Digit(s string) int { return lib.Parse(s) }

// Sum calls a method of a type of the other module.
func Sum(p lib.Point) int { return p.Sum() }

// Next has a parameter of a named type of the other module.
func Next(id lib.ID) int { return int(id) + 1 }

// Limit uses a constant of the other module: go2lean uses its value.
func Limit() int { return lib.Max }

// Def reads a variable of the other module.
func Def() int { return lib.Default }

// Area calls a method of an interface of the other module.
func Area(s lib.Shape) int { return s.Area() }

// Holder has a field of a type of the other module, and an embedded one.
type Holder struct {
	p lib.Point
	lib.ID
}
