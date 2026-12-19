// Package fraction calls a function of another package (numbers.Gcd), for
// go2lean issue #6. Its proof uses the contract of Gcd, not its code.
package fraction

import "cmd/go2lean/examples/numbers"

// Reduce divides n and d by their greatest common divisor. The contract of
// Gcd says that the divisor is not zero when d is not zero, so the division
// does not panic. (rd > 0 needs gcd <= d, which the contract of Gcd does not
// say, so the contract here says only rd >= 0.)
//
//lean:requires n >= 0 && d > 0
//lean:ensures  rd >= 0 && rn >= 0
func Reduce(n, d int) (rn, rd int) {
	g := numbers.Gcd(n, d)
	return n / g, d / g
}
