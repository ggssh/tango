package mathx

import "testing"

func TestClamp(t *testing.T) {
	for _, tc := range []struct {
		x, lo, hi, want int
	}{
		{-1, 0, 10, 0},
		{5, 0, 10, 5},
		{11, 0, 10, 10},
		{7, 7, 7, 7},
	} {
		if got := Clamp(tc.x, tc.lo, tc.hi); got != tc.want {
			t.Fatalf("Clamp(%d, %d, %d) = %d, want %d", tc.x, tc.lo, tc.hi, got, tc.want)
		}
	}
}

func TestGcd(t *testing.T) {
	if got := Gcd(48, 18); got != 6 {
		t.Fatalf("Gcd(48, 18) = %d, want 6", got)
	}
	if got := Gcd(0, 0); got != 0 {
		t.Fatalf("Gcd(0, 0) = %d, want 0", got)
	}
}

func TestIsqrt(t *testing.T) {
	for _, tc := range []struct{ n, want int }{
		{0, 0},
		{1, 1},
		{15, 3},
		{16, 4},
		{1000000, 1000},
	} {
		if got := Isqrt(tc.n); got != tc.want {
			t.Fatalf("Isqrt(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}
}

func TestSearch(t *testing.T) {
	a := []int64{1, 3, 3, 7, 9}
	for _, tc := range []struct {
		target int64
		want   int
	}{
		{0, 0},
		{1, 0},
		{3, 1},
		{8, 4},
		{10, 5},
	} {
		if got := Search(a, tc.target); got != tc.want {
			t.Fatalf("Search(%v, %d) = %d, want %d", a, tc.target, got, tc.want)
		}
	}
}
