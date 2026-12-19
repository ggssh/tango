package strfuncs

import (
	"slices"
	"testing"
)

func TestStrFuncs(t *testing.T) {
	if got := FirstSpace("ab\tc d"); got != 2 {
		t.Errorf("FirstSpace = %d", got)
	}
	if got := FirstSpace("é"); got != -1 {
		t.Errorf("FirstSpace = %d", got)
	}
	if got := IndexWhere("ab c", func(r rune) bool { return r == ' ' }); got != 2 {
		t.Errorf("IndexWhere = %d", got)
	}
	if !HasDigit("a1") || HasDigit("ab") {
		t.Error("HasDigit")
	}
	if got := FirstDigit("héllo7"); got != 6 {
		t.Errorf("FirstDigit = %d", got)
	}
	if got := LastDot("a.b.c"); got != 3 {
		t.Errorf("LastDot = %d", got)
	}
	if got := LastNonASCII("aé\xffb"); got != 3 {
		t.Errorf("LastNonASCII = %d", got)
	}
	if got := TrimNonASCII("é\xffa\xe2\x80"); got != "a" {
		t.Errorf("TrimNonASCII = %q", got)
	}
	if got := TrimDashes("--a-b--"); got != "a-b" {
		t.Errorf("TrimDashes = %q", got)
	}
	if got := TrimLeadingZeros("0012"); got != "12" {
		t.Errorf("TrimLeadingZeros = %q", got)
	}
	if got := TrimTrailingDots("a.."); got != "a" {
		t.Errorf("TrimTrailingDots = %q", got)
	}
	if got := DropDashes("a-b-é"); got != "ABé" {
		t.Errorf("DropDashes = %q", got)
	}
	if got := Words(",a;;b,"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Words = %q", got)
	}
	if got := CountWords("a,b,c"); got != 3 {
		t.Errorf("CountWords = %d", got)
	}
}
