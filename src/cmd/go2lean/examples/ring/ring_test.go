package ring

import "testing"

func TestRing(t *testing.T) {
	r := New(3)
	for i := 1; i <= 3; i++ {
		if !r.Push(i) {
			t.Fatalf("Push(%d) = false", i)
		}
	}
	if r.Push(4) {
		t.Error("Push to a full ring = true")
	}
	for i := 1; i <= 3; i++ {
		if x, ok := r.Pop(); !ok || x != i {
			t.Errorf("Pop() = %d, %v; want %d", x, ok, i)
		}
	}
	if _, ok := r.Pop(); ok {
		t.Error("Pop from an empty ring = true")
	}
	r.Push(5)
	if r.Len() != 1 {
		t.Error("Len")
	}
}
