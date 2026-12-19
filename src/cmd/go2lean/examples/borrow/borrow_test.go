package borrow

import (
	"slices"
	"testing"
)

func TestBorrow(t *testing.T) {
	a := []int{1, 2, 3, 4, 5}
	FillPart(a, 1, 3, 9)
	if !slices.Equal(a, []int{1, 9, 9, 4, 5}) {
		t.Errorf("FillPart = %v", a)
	}
	ZeroPrefix(a, 2)
	if !slices.Equal(a, []int{0, 0, 9, 4, 5}) {
		t.Errorf("ZeroPrefix = %v", a)
	}
	h := NewHist(7)
	if !slices.Equal(h.Bins, []int{7, 7, 7, 7}) {
		t.Errorf("NewHist = %v", h.Bins)
	}
	rows := [][]int{{1, 2}, {3, 4}}
	FillRow(rows, 1, 0)
	if !slices.Equal(rows[1], []int{0, 0}) || !slices.Equal(rows[0], []int{1, 2}) {
		t.Errorf("FillRow = %v", rows)
	}
	if got := Set(4); got != 4 {
		t.Errorf("Set = %d", got)
	}
	if got := AddTwice(1, 3); got != 7 {
		t.Errorf("AddTwice = %d", got)
	}
}
