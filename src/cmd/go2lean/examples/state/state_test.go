package state

import (
	"bytes"
	"strings"
	"testing"
)

func TestStars(t *testing.T) {
	if got := Stars(3); got != "***" {
		t.Errorf("Stars(3) = %q", got)
	}
	if got := Stars(0); got != "" {
		t.Errorf("Stars(0) = %q", got)
	}
}

func TestQuoteIndent(t *testing.T) {
	if got := Quote("ab"); got != `"ab"` {
		t.Errorf("Quote = %q", got)
	}
	if got := Indent("x", 2); got != "    x" {
		t.Errorf("Indent = %q", got)
	}
}

func TestRuneBytes(t *testing.T) {
	for _, r := range []rune{'a', 'é', '世', '😀', -1, 0xD800} {
		if got := RuneBytes(r); len(got) < 1 || len(got) > 4 {
			t.Errorf("RuneBytes(%d) = %v", r, got)
		}
	}
	if got := RuneBytes('é'); !bytes.Equal(got, []byte("é")) {
		t.Errorf("RuneBytes = %v", got)
	}
}

func TestCopyAppend(t *testing.T) {
	if got := Copy([]byte("hello")); got != 5 {
		t.Errorf("Copy = %d", got)
	}
	var b strings.Builder
	Append(&b, "ab")
	Append(&b, "cd")
	if b.String() != "abcd" {
		t.Errorf("Append = %q", b.String())
	}
	if got := Reset(&b); got != "abcd" || b.Len() != 0 {
		t.Errorf("Reset = %q, %d", got, b.Len())
	}
}

func TestReportSink(t *testing.T) {
	var w bytes.Buffer
	Report(&w, "n", 4)
	if got := w.String(); got != "n: 4\ndone\n" {
		t.Errorf("Report = %q", got)
	}
	var s Sink
	s.Line("a")
	s.Line("bc")
	if s.Text() != "a\nbc\n" || s.lines != 2 {
		t.Errorf("Sink = %q, %d", s.Text(), s.lines)
	}
}

func TestFromStringGrow(t *testing.T) {
	if got := FromString("ab"); got != 3 {
		t.Errorf("FromString = %d", got)
	}
	if got := Grow(10); got != "" {
		t.Errorf("Grow = %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("Grow(-1) did not panic")
		}
	}()
	Grow(-1)
}
