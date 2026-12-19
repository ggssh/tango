package fraction

import "testing"

func TestReduce(t *testing.T) {
	if n, d := Reduce(6, 8); n != 3 || d != 4 {
		t.Errorf("Reduce(6, 8) = %d/%d", n, d)
	}
	if n, d := Reduce(0, 5); n != 0 || d != 1 {
		t.Errorf("Reduce(0, 5) = %d/%d", n, d)
	}
}
