package timeparse

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	if got := Deadline("2023-11-14T22:13:20Z"); got != 1700000000 {
		t.Errorf("Deadline = %d", got)
	}
	if got := Deadline("yesterday"); got != 0 {
		t.Errorf("Deadline of text that is not a time = %d", got)
	}
	if got := Timeout("1m30s", time.Hour); got != 90*time.Second {
		t.Errorf("Timeout = %v", got)
	}
	if got := Timeout("soon", time.Hour); got != time.Hour {
		t.Errorf("Timeout default = %v", got)
	}
	if got, err := Span("2023-01-01", "2023-01-03"); got != 48*time.Hour || err != nil {
		t.Errorf("Span = %v, %v", got, err)
	}
	if _, err := Span("2023-01-01", "x"); err == nil {
		t.Error("Span of a text that is not a date")
	}
	if got := Rounded("89s"); got != time.Minute {
		t.Errorf("Rounded = %v", got)
	}
}
