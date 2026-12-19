package stack

import "testing"

func TestStack(t *testing.T) {
	s := New()
	for i := 1; i <= 3; i++ {
		s.Push(i)
		if !s.peeks(i) {
			t.Fatalf("peeks(%d) = false after Push", i)
		}
	}
	if s.Len() != 3 {
		t.Errorf("Len() = %d, want 3", s.Len())
	}
	for i := 3; i >= 1; i-- {
		if !s.peeks(i) {
			t.Errorf("peeks(%d) = false before Pop", i)
		}
		if v := s.Pop(); v != i {
			t.Errorf("Pop() = %d, want %d", v, i)
		}
	}
	if s.Len() != 0 || s.top != nil {
		t.Error("the stack is not empty")
	}
}
