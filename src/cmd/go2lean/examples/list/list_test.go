package list

import "testing"

func TestList(t *testing.T) {
	l := &List{}
	for i := 1; i <= 3; i++ {
		l.PushFront(i)
	}
	if l.Len() != 3 || l.n != 3 {
		t.Errorf("Len = %d, n = %d", l.Len(), l.n)
	}
	for i := 3; i >= 1; i-- {
		if v, ok := l.PopFront(); !ok || v != i {
			t.Errorf("PopFront() = %d, %v; want %d", v, ok, i)
		}
	}
	if _, ok := l.PopFront(); ok || l.Len() != 0 {
		t.Error("PopFront on an empty list")
	}
}
