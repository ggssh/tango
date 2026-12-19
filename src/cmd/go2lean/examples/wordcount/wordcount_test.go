package wordcount

import "testing"

func TestCount(t *testing.T) {
	got := Count([]string{"a", "b", "a"})
	if len(got) != 2 || got["a"] != 2 || got["b"] != 1 {
		t.Errorf("Count = %v", got)
	}
	if Total(got) != 3 {
		t.Errorf("Total = %d", Total(got))
	}
}
