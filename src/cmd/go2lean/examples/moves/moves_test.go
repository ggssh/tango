package moves

import (
	"slices"
	"testing"
)

func TestMoves(t *testing.T) {
	s := NewStack(3)
	if !slices.Equal(s.items, []int{0, 1, 2}) {
		t.Errorf("NewStack = %v", s.items)
	}
	if got := s.Pop(); got != 2 || !slices.Equal(s.items, []int{0, 1}) {
		t.Errorf("Pop = %d, %v", got, s.items)
	}
	s.Replace(2)
	if !slices.Equal(s.items, []int{0, 0}) {
		t.Errorf("Replace = %v", s.items)
	}
	if got := Ends([]int{3, 4, 5}); got != 8 {
		t.Errorf("Ends = %d", got)
	}
	if got := Grown(2, 7); !slices.Equal(got, []int{0, 0, 7}) {
		t.Errorf("Grown = %v", got)
	}
	if got := Counts(1, 2); len(got) != 1 || got[1] != 2 {
		t.Errorf("Counts = %v", got)
	}
}
