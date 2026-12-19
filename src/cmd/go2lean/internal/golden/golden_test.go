package golden

import (
	"errors"
	"strings"
	"testing"
)

// fakeTranslate is a translator for the harness tests. It makes the input
// upper case, and rejects input that has the word "unsafe".
func fakeTranslate(src []byte) (string, error) {
	if strings.Contains(string(src), "unsafe") {
		return "", errors.New("input.go:3:8: unsupported: package unsafe")
	}
	return strings.ToUpper(string(src)), nil
}

func TestRun(t *testing.T) {
	Run(t, "testdata", fakeTranslate)
}

func TestDiff(t *testing.T) {
	got := diff("a\nb\nc", "a\nx\nc")
	if !strings.Contains(got, "line 2") || !strings.Contains(got, "want: b") || !strings.Contains(got, "got:  x") {
		t.Errorf("diff = %q", got)
	}
}
