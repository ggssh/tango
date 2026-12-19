package sort

import (
	"slices"
	"testing"
)

func TestInsertionSort(t *testing.T) {
	for _, in := range [][]int{nil, {1}, {2, 1}, {3, 1, 2}, {5, 5, 1, 4, 1}} {
		a := slices.Clone(in)
		InsertionSort(a)
		want := slices.Clone(in)
		slices.Sort(want)
		if !slices.Equal(a, want) {
			t.Errorf("InsertionSort(%v) = %v, want %v", in, a, want)
		}
	}
}

func FuzzInsertionSort(f *testing.F) {
	f.Add([]byte{3, 1, 2})
	f.Fuzz(func(t *testing.T, raw []byte) {
		a := make([]int, len(raw))
		for i, b := range raw {
			a[i] = int(b) - 128
		}
		want := slices.Clone(a)
		slices.Sort(want)
		InsertionSort(a)
		if !slices.Equal(a, want) {
			t.Errorf("got %v, want %v", a, want)
		}
	})
}
