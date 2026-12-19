package clock

import (
	"testing"
	"time"
)

func TestDurations(t *testing.T) {
	for i, want := range []time.Duration{100, 200, 400, 800, 1600, 3200, 6400} {
		if got := Backoff(i); got != want*time.Millisecond {
			t.Errorf("Backoff(%d) = %v", i, got)
		}
	}
	if got := Backoff(-3); got != 100*time.Millisecond {
		t.Errorf("Backoff(-3) = %v", got)
	}
	if got := Backoff(100); got != 6400*time.Millisecond {
		t.Errorf("Backoff(100) = %v", got)
	}
	if got := Millis(1500 * time.Microsecond); got != 1 {
		t.Errorf("Millis = %d", got)
	}
	if got := Micros(-1500 * time.Nanosecond); got != -1 {
		t.Errorf("Micros = %d", got)
	}
	if got := Secs(1500 * time.Millisecond); got != 1.5 {
		t.Errorf("Secs = %v", got)
	}
	if got := Mins(90 * time.Second); got != 1.5 {
		t.Errorf("Mins = %v", got)
	}
	if got := Hrs(90 * time.Minute); got != 1.5 {
		t.Errorf("Hrs = %v", got)
	}
	if got := Half(-5); got != 0 {
		t.Errorf("Half(-5) = %v", got)
	}
	if got := Half(5); got != 2 {
		t.Errorf("Half(5) = %v", got)
	}
	if got := Whole(2500 * time.Millisecond); got != 2*time.Second {
		t.Errorf("Whole = %v", got)
	}
	if got := Magnitude(-time.Second); got != time.Second {
		t.Errorf("Magnitude = %v", got)
	}
	if got := Describe(90 * time.Second); got != "1m30s" {
		t.Errorf("Describe = %q", got)
	}
	if Default != 30*time.Second {
		t.Errorf("Default = %v", Default)
	}
}

func TestTimes(t *testing.T) {
	start := time.Unix(100, 0)
	end := time.Unix(130, 500)
	if got := Elapsed(start, end); got != 30*time.Second+500 {
		t.Errorf("Elapsed = %v", got)
	}
	if got := Elapsed(end, start); got != 0 {
		t.Errorf("Elapsed reversed = %v", got)
	}
	if got := Deadline(start, time.Minute); got.Unix() != 160 {
		t.Errorf("Deadline = %v", got)
	}
	if !Expired(start, end) || Expired(end, start) {
		t.Error("Expired")
	}
	if !SameInstant(start, time.Unix(100, 0)) || SameInstant(start, end) {
		t.Error("SameInstant")
	}
	if got := Age(time.Time{}); got != -1 {
		t.Errorf("Age(zero) = %d", got)
	}
	if got := Age(start); got != 100 {
		t.Errorf("Age = %d", got)
	}
	if got := Stamp(-5); got != -5 {
		t.Errorf("Stamp = %d", got)
	}
	if got := Gap(5, 7); got != -2*time.Second {
		t.Errorf("Gap = %v", got)
	}
	if Order(1, 2) != -1 || Order(2, 2) != 0 || Order(3, 2) != 1 {
		t.Error("Order")
	}
	if got := Shift(10, -2500*time.Millisecond); got != 7 {
		t.Errorf("Shift = %d", got)
	}
	if zero, after := Epoch(0); zero || after {
		t.Errorf("Epoch(0) = %v, %v", zero, after)
	}
	if zero, after := Epoch(1000000000); zero || !after {
		t.Errorf("Epoch(1e9) = %v, %v", zero, after)
	}
	if d := Measure(func() int { return 1 }); d < 0 {
		t.Errorf("Measure = %v", d)
	}
}
