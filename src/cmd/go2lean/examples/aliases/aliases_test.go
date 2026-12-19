package aliases

import (
	"slices"
	"testing"
)

func TestAliases(t *testing.T) {
	if got := Moved(1, 2); got != (Point{1, 2}) {
		t.Errorf("Moved = %v", got)
	}
	a := []int{1, 2, 3}
	Inc(a, 1)
	if !slices.Equal(a, []int{1, 3, 3}) {
		t.Errorf("Inc = %v", a)
	}
	l := &List{head: &Node{Val: 1}, n: 1}
	SetFirst(l, 5)
	if l.head.Val != 5 || l.n != 1 {
		t.Errorf("SetFirst = %v", l.head)
	}
	SetFirst(&List{}, 5)
	b := []int{0, 0, 0, 0}
	Fill(b, 1, 3, 7)
	if !slices.Equal(b, []int{0, 7, 7, 0}) {
		t.Errorf("Fill = %v", b)
	}
}
