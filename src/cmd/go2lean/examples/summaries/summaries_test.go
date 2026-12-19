package summaries

import "testing"

func TestSummaries(t *testing.T) {
	c := NewCounter(3)
	if c.N != 3 || c.Step != 1 || c.Next() != 4 {
		t.Errorf("NewCounter = %v", c)
	}
	if got := Ahead(5); got != 7 {
		t.Errorf("Ahead = %d", got)
	}
	if got := Shifted(2, 3); got != 6 {
		t.Errorf("Shifted = %d", got)
	}
	if got := First(&List{}); got != 0 {
		t.Errorf("First of an empty list = %d", got)
	}
	if got := First(&List{head: &Node{Val: 4}}); got != 4 {
		t.Errorf("First = %d", got)
	}
}
