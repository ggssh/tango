// Package semantics has the edge cases of Go integer arithmetic. The
// differential test (go2lean run-diff) checks that the Lean model gives the
// same results as Go, with edge inputs such as MinInt64 and MaxInt64.
// (Go specification: "Integer overflow", "Arithmetic operators",
// "Conversions between numeric types".)
package semantics

// Wrap overflows at MaxInt64 to MinInt64.
func Wrap(x int64) int64 { return x + 1 }

// Neg8 gives -MinInt8 = MinInt8.
func Neg8(x int8) int8 { return -x }

// Mul32 wraps modulo 2^32.
func Mul32(x, y int32) int32 { return x * y }

// Div truncates toward zero, and MinInt64 / -1 = MinInt64.
//
//lean:requires b != 0
func Div(a, b int64) int64 { return a / b }

// Rem has the sign of a.
//
//lean:requires b != 0
func Rem(a, b int64) int64 { return a % b }

// DivPanics panics when b is zero: the differential test compares the panic.
//
//lean:requires b != 0
func DivPanics(a, b int) int { return a / b }

// ShiftR is an arithmetic shift for a signed type.
func ShiftR(x int32) int32 { return x >> 3 }

// ShiftL drops the high bits.
func ShiftL(x uint16) uint16 { return x << 5 }

// ToInt8 truncates.
func ToInt8(x int64) int8 { return int8(x) }

// ToUint32 sign-extends, then reads the bits as unsigned.
func ToUint32(x int16) uint32 { return uint32(x) }

// ToInt64 reads the bits of a uint64 as signed.
func ToInt64(x uint64) int64 { return int64(x) }

// SubU wraps below zero.
func SubU(x, y uint8) uint8 { return x - y }

// AndNot clears the bits of y.
func AndNot(x, y uint8) uint8 { return x &^ y }

// Bits uses xor and complement.
func Bits(x, y int16) int16 { return ^x ^ y }

// MinMax uses the built-ins min and max.
func MinMax(a, b, c int) int { return min(a, b) - max(b, c) }
