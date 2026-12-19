package utf8

import (
	"math/rand"
	"testing"
	std "unicode/utf8"
)

// TestSameAsStd checks that this copy gives the same results as unicode/utf8.
func TestSameAsStd(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100000; i++ {
		p := make([]byte, rng.Intn(6))
		rng.Read(p)
		s := string(p)
		r := rune(rng.Int31n(0x120000)) - 0x1000
		if FullRune(p) != std.FullRune(p) || FullRuneInString(s) != std.FullRuneInString(s) {
			t.Fatalf("FullRune(%q)", p)
		}
		r1, n1 := DecodeRune(p)
		r2, n2 := std.DecodeRune(p)
		if r1 != r2 || n1 != n2 {
			t.Fatalf("DecodeRune(%q)", p)
		}
		r1, n1 = DecodeLastRuneInString(s)
		r2, n2 = std.DecodeLastRuneInString(s)
		if r1 != r2 || n1 != n2 {
			t.Fatalf("DecodeLastRuneInString(%q)", s)
		}
		if RuneCount(p) != std.RuneCount(p) || RuneLen(r) != std.RuneLen(r) || ValidRune(r) != std.ValidRune(r) {
			t.Fatalf("RuneCount, RuneLen or ValidRune: %q %d", p, r)
		}
		if Valid(p) != std.Valid(p) || ValidString(s) != std.ValidString(s) {
			t.Fatalf("Valid(%q)", p)
		}
		long := append([]byte("hello, world, this is ASCII text "), p...)
		if Valid(long) != std.Valid(long) || ValidString(string(long)) != std.ValidString(string(long)) {
			t.Fatalf("Valid(%q)", long)
		}
		if string(AppendRune([]byte("x"), r)) != string(std.AppendRune([]byte("x"), r)) {
			t.Fatalf("AppendRune(%d)", r)
		}
		a, b := make([]byte, 4), make([]byte, 4)
		if EncodeRune(a, r) != std.EncodeRune(b, r) || string(a) != string(b) {
			t.Fatalf("EncodeRune(%d)", r)
		}
	}
}
