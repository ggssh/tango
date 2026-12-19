package stats

import "testing"

func TestStats(t *testing.T) {
	if m := Median([]int{5, 1, 3}); m != 3 {
		t.Errorf("Median = %d", m)
	}
	if UsesTrusted(4) != 9 {
		t.Error("UsesTrusted")
	}
}
