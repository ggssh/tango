package numbers

import (
	"math"
	"testing"
)

func TestGcd(t *testing.T) {
	for _, tc := range []struct{ a, b, want int }{
		{0, 0, 0}, {0, 5, 5}, {5, 0, 5}, {12, 18, 6}, {17, 5, 1}, {math.MaxInt64, math.MaxInt64, math.MaxInt64},
	} {
		if got := Gcd(tc.a, tc.b); got != tc.want {
			t.Errorf("Gcd(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestIsPrime(t *testing.T) {
	primes := map[int]bool{2: true, 3: true, 5: true, 7: true, 11: true, 13: true}
	for n := -3; n < 15; n++ {
		if got := IsPrime(n); got != primes[n] {
			t.Errorf("IsPrime(%d) = %v", n, got)
		}
	}
	if !IsPrime(math.MaxInt32) { // 2^31-1 is prime
		t.Error("IsPrime(MaxInt32) = false")
	}
	if IsPrime(math.MaxInt64) { // 2^63-1 = 7^2 × 73 × …
		t.Error("IsPrime(MaxInt64) = true")
	}
}

func TestIsqrt(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 15, 16, 17, 99, 100, 1 << 40, math.MaxInt64} {
		r := Isqrt(n)
		if r < 0 || r > 3037000499 || r*r > n || (r+1 <= 3037000499 && (r+1)*(r+1) <= n) {
			t.Errorf("Isqrt(%d) = %d", n, r)
		}
	}
}
