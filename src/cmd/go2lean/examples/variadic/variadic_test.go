package variadic

import (
	"slices"
	"testing"
)

func TestVariadic(t *testing.T) {
	if got := Three(4, 5, 6); got != 3 {
		t.Errorf("Three = %d", got)
	}
	if got := None(); got != 0 {
		t.Errorf("None = %d", got)
	}
	if got := FirstOf(7, 8); got != 7 {
		t.Errorf("FirstOf = %d", got)
	}
	if got := FirstOfSlice([]int{9, 1}); got != 9 {
		t.Errorf("FirstOfSlice = %d", got)
	}
	if got := First(2); got != 2 {
		t.Errorf("First = %d", got)
	}
	a := []int{1, 2, 3}
	ZeroAll(a)
	if !slices.Equal(a, []int{0, 0, 0}) {
		t.Errorf("ZeroAll = %v", a)
	}
	if got := Unchanged(5); got != 5 {
		t.Errorf("Unchanged = %d", got)
	}
}
