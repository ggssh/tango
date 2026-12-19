package iosync

import (
	"bytes"
	"flag"
	"strings"
	"testing"
)

func TestClamp(t *testing.T) {
	for _, c := range [][4]int{{5, 1, 9, 5}, {0, 1, 9, 1}, {10, 1, 9, 9}} {
		if got := Clamp(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("Clamp(%d, %d, %d) = %d", c[0], c[1], c[2], got)
		}
	}
}

func TestCounter(t *testing.T) {
	var c Counter
	c.Inc()
	c.Inc()
	if got := c.Value(); got != 2 {
		t.Errorf("Value = %d", got)
	}
}

func TestStats(t *testing.T) {
	s := &Stats{misses: 2}
	s.Hit()
	if got := s.Total(); got != 3 {
		t.Errorf("Total = %d", got)
	}
}

func TestReport(t *testing.T) {
	var b bytes.Buffer
	if got := Report(&b, []int{4, 5}); got != 2 {
		t.Errorf("Report = %d", got)
	}
	if want := "value 4\nvalue 5\ntotal 2\ndone\n"; b.String() != want {
		t.Errorf("text = %q", b.String())
	}
	if got := ReportErr([]int{1}); got != 1 {
		t.Errorf("ReportErr = %d", got)
	}
}

func TestShow(t *testing.T) {
	if got := Show(1); got != 2 {
		t.Errorf("Show = %d", got)
	}
}

func TestCopy(t *testing.T) {
	var b bytes.Buffer
	Copy(&b, strings.NewReader("abc"))
	if b.String() != "abc" {
		t.Errorf("Copy = %q", b.String())
	}
}

func TestExit(t *testing.T) {
	if got := ExitOn(3); got != 3 {
		t.Errorf("ExitOn = %d", got)
	}
	if got := FatalOn(3); got != 4 {
		t.Errorf("FatalOn = %d", got)
	}
}

func TestGetenv(t *testing.T) {
	t.Setenv("IOSYNC_SET", "x")
	t.Setenv("IOSYNC_EMPTY", "")
	if got := Getenv("IOSYNC_SET", "d"); got != "x" {
		t.Errorf("Getenv = %q", got)
	}
	if got := Getenv("IOSYNC_EMPTY", "d"); got != "d" {
		t.Errorf("Getenv = %q", got)
	}
}

func TestConfigure(t *testing.T) {
	// The flags of the test binary are parsed already: Configure defines its
	// own, once, and reads their defaults.
	if flag.Lookup("count") != nil {
		t.Skip("Configure ran already")
	}
	var b bytes.Buffer
	if got := Configure(&b); got != 1 {
		t.Errorf("Configure = %d", got)
	}
	if b.Len() != 0 {
		t.Errorf("text = %q", b.String())
	}
}
