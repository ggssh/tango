package abs

import (
	"math"
	"testing"
)

func TestAbs(t *testing.T) {
	for _, tc := range []struct{ in, want int64 }{
		{0, 0}, {1, 1}, {-1, 1}, {math.MaxInt64, math.MaxInt64}, {math.MinInt64 + 1, math.MaxInt64},
	} {
		if got := Abs(tc.in); got != tc.want {
			t.Errorf("Abs(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// TestAbsMinInt64 shows the defect that the requires line excludes.
func TestAbsMinInt64(t *testing.T) {
	if got := Abs(math.MinInt64); got >= 0 {
		t.Errorf("Abs(MinInt64) = %d; expected a negative result from overflow", got)
	}
}
