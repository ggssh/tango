package stdcalls

import "math/bits"

// BitLen gives the number of bits that x needs.
//
//lean:ensures 0 <= result && result <= 64
func BitLen(x uint64) int {
	return bits.Len64(x)
}

// Widths gives the length and the leading zeros of x.
//
//lean:ensures 0 <= n && n <= 64 && 0 <= zeros && zeros <= 64
func Widths(x uint) (n, zeros int) {
	return bits.Len(x), bits.LeadingZeros(x)
}

// Zeros gives the leading and trailing zero bits of x, and of y.
//
//lean:ensures x == 0 ==> trailing == 64
//lean:ensures 0 <= leading && leading <= 64 && 0 <= trailing && trailing <= 64
//lean:ensures 0 <= leading32 && leading32 <= 32 && 0 <= trailing32 && trailing32 <= 32
func Zeros(x uint64, y uint32) (leading, trailing, leading32, trailing32 int) {
	return bits.LeadingZeros64(x), bits.TrailingZeros64(x), bits.LeadingZeros32(y), bits.TrailingZeros32(y)
}

// TrailingZerosOf gives the trailing zero bits of x.
//
//lean:ensures 0 <= result && result <= 64
func TrailingZerosOf(x uint) int {
	return bits.TrailingZeros(x)
}

// Ones counts the one bits of x and of y.
//
//lean:ensures 0 <= n64 && n64 < 128 && 0 <= n32 && n32 <= 32
func Ones(x uint64, y uint32) (n64, n32 int) {
	return bits.OnesCount64(x), bits.OnesCount32(y)
}

// Rotate rotates x and y left by k bits (right for a negative k).
func Rotate(x uint64, y uint32, k int) (uint64, uint32) {
	return bits.RotateLeft64(x, k), bits.RotateLeft32(y, k)
}

// AddCarry adds x and y with the carry c, as 64-bit and as 32-bit numbers.
//
//lean:ensures carry <= 1 && carry32 <= 1
func AddCarry(x, y uint64, c bool) (sum, carry uint64, sum32, carry32 uint32) {
	var in uint64
	if c {
		in = 1
	}
	sum, carry = bits.Add64(x, y, in)
	sum32, carry32 = bits.Add32(uint32(x), uint32(y), uint32(in))
	return
}

// SubBorrow subtracts y from x with no borrow in.
//
//lean:ensures borrow <= 1
func SubBorrow(x, y uint64) (diff, borrow uint64) {
	return bits.Sub64(x, y, 0)
}

// MulFull gives the 128-bit product of x and y.
func MulFull(x, y uint64) (hi, lo uint64) {
	return bits.Mul64(x, y)
}
