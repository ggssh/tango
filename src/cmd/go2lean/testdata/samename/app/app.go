// Package app calls the methods of lib. The call of A.Fill writes a slice
// that is not a variable, and the other calls do not write.
package app

import "example.com/samename/lib"

func WriteA() {
	lib.A{}.Fill([]int{1})
}

func ReadB() {
	lib.B{}.Fill([]int{1})
}

func ReadFill() {
	lib.Fill([]int{1})
}
