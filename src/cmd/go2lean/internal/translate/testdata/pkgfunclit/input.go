package pkgfunclit

// A function literal in the value of a package variable is in no function.
var double = func(x int) int { return x * 2 }

var offset = 3

var shift = func(x int) int { return x + offset }

func Apply(x int) int { return double(shift(x)) }
