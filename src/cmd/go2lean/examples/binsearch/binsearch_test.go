package binsearch

import (
	"slices"
	"testing"
)

func TestSearch(t *testing.T) {
	a := []int64{1, 3, 3, 5, 8}
	for target := int64(0); target <= 9; target++ {
		want, _ := slices.BinarySearch(a, target)
		if got := Search(a, target); got != want {
			t.Errorf("Search(%v, %d) = %d, want %d", a, target, got, want)
		}
	}
	if got := Search(nil, 1); got != 0 {
		t.Errorf("Search(nil, 1) = %d, want 0", got)
	}
}

func FuzzSearch(f *testing.F) {
	f.Add([]byte{1, 2, 3}, int64(2))
	f.Fuzz(func(t *testing.T, raw []byte, target int64) {
		a := make([]int64, len(raw))
		for i, b := range raw {
			a[i] = int64(b)
		}
		slices.Sort(a)
		want, _ := slices.BinarySearch(a, target)
		if got := Search(a, target); got != want {
			t.Errorf("Search(%v, %d) = %d, want %d", a, target, got, want)
		}
	})
}
