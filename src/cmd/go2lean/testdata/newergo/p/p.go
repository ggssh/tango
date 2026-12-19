// Package p is in a module whose toolchain line needs a newer Go than
// go2lean was built with.
package p

//lean:ensures result >= 0
func F() int { return 1 }
