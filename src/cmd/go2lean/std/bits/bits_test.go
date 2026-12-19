package bits

import (
	std "math/bits"
	"math/rand"
	"testing"
)

// TestTables checks that each table has the bytes of the string constant of
// math/bits: the function of the table on each byte.
func TestTables(t *testing.T) {
	for x := 0; x < 256; x++ {
		b := uint8(x)
		if int(ntz8tab[x]) != std.TrailingZeros8(b) || int(pop8tab[x]) != std.OnesCount8(b) ||
			rev8tab[x] != std.Reverse8(b) || int(len8tab[x]) != std.Len8(b) {
			t.Fatalf("tables at %d", x)
		}
	}
}

// TestSameAsStd checks that this copy gives the same results as math/bits:
// on each 8-bit and 16-bit value, and on random 32-bit and 64-bit values with
// many zero bits.
func TestSameAsStd(t *testing.T) {
	for x := 0; x < 1<<16; x++ {
		b, h := uint8(x), uint16(x)
		if LeadingZeros8(b) != std.LeadingZeros8(b) || TrailingZeros8(b) != std.TrailingZeros8(b) ||
			OnesCount8(b) != std.OnesCount8(b) || Len8(b) != std.Len8(b) || Reverse8(b) != std.Reverse8(b) ||
			RotateLeft8(b, x-300) != std.RotateLeft8(b, x-300) {
			t.Fatalf("8 bits: %d", x)
		}
		if LeadingZeros16(h) != std.LeadingZeros16(h) || TrailingZeros16(h) != std.TrailingZeros16(h) ||
			OnesCount16(h) != std.OnesCount16(h) || Len16(h) != std.Len16(h) || Reverse16(h) != std.Reverse16(h) ||
			ReverseBytes16(h) != std.ReverseBytes16(h) || RotateLeft16(h, x-300) != std.RotateLeft16(h, x-300) {
			t.Fatalf("16 bits: %d", x)
		}
	}
	rng := rand.New(rand.NewSource(1))
	r64 := func() uint64 {
		x := rng.Uint64()
		switch rng.Intn(4) {
		case 0:
			x >>= uint(rng.Intn(64))
		case 1:
			x <<= uint(rng.Intn(64))
		case 2:
			x = uint64(rng.Intn(3))
		}
		return x
	}
	for i := 0; i < 1000000; i++ {
		x, y, c := r64(), r64(), uint64(rng.Intn(2))
		k := rng.Intn(400) - 200
		x32, y32, c32 := uint32(x), uint32(y), uint32(c)
		if LeadingZeros64(x) != std.LeadingZeros64(x) || TrailingZeros64(x) != std.TrailingZeros64(x) ||
			OnesCount64(x) != std.OnesCount64(x) || Len64(x) != std.Len64(x) || Reverse64(x) != std.Reverse64(x) ||
			ReverseBytes64(x) != std.ReverseBytes64(x) || RotateLeft64(x, k) != std.RotateLeft64(x, k) {
			t.Fatalf("64 bits: %d %d", x, k)
		}
		if LeadingZeros32(x32) != std.LeadingZeros32(x32) || TrailingZeros32(x32) != std.TrailingZeros32(x32) ||
			OnesCount32(x32) != std.OnesCount32(x32) || Len32(x32) != std.Len32(x32) || Reverse32(x32) != std.Reverse32(x32) ||
			ReverseBytes32(x32) != std.ReverseBytes32(x32) || RotateLeft32(x32, k) != std.RotateLeft32(x32, k) {
			t.Fatalf("32 bits: %d %d", x32, k)
		}
		u := uint(x)
		if LeadingZeros(u) != std.LeadingZeros(u) || TrailingZeros(u) != std.TrailingZeros(u) ||
			OnesCount(u) != std.OnesCount(u) || Len(u) != std.Len(u) || Reverse(u) != std.Reverse(u) ||
			ReverseBytes(u) != std.ReverseBytes(u) || RotateLeft(u, k) != std.RotateLeft(u, k) {
			t.Fatalf("uint: %d %d", u, k)
		}
		s1, c1 := Add64(x, y, c)
		s2, c2 := std.Add64(x, y, c)
		d1, b1 := Sub64(x, y, c)
		d2, b2 := std.Sub64(x, y, c)
		h1, l1 := Mul64(x, y)
		h2, l2 := std.Mul64(x, y)
		if s1 != s2 || c1 != c2 || d1 != d2 || b1 != b2 || h1 != h2 || l1 != l2 {
			t.Fatalf("Add64, Sub64 or Mul64: %d %d %d", x, y, c)
		}
		s3, c3 := Add32(x32, y32, c32)
		s4, c4 := std.Add32(x32, y32, c32)
		d3, b3 := Sub32(x32, y32, c32)
		d4, b4 := std.Sub32(x32, y32, c32)
		h3, l3 := Mul32(x32, y32)
		h4, l4 := std.Mul32(x32, y32)
		if s3 != s4 || c3 != c4 || d3 != d4 || b3 != b4 || h3 != h4 || l3 != l4 {
			t.Fatalf("Add32, Sub32 or Mul32: %d %d %d", x32, y32, c32)
		}
		s5, c5 := Add(u, uint(y), uint(c))
		s6, c6 := std.Add(u, uint(y), uint(c))
		d5, b5 := Sub(u, uint(y), uint(c))
		d6, b6 := std.Sub(u, uint(y), uint(c))
		h5, l5 := Mul(u, uint(y))
		h6, l6 := std.Mul(u, uint(y))
		if s5 != s6 || c5 != c6 || d5 != d6 || b5 != b6 || h5 != h6 || l5 != l6 {
			t.Fatalf("Add, Sub or Mul: %d %d %d", u, y, c)
		}
	}
}
