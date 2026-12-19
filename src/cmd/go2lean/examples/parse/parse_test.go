package parse

import "testing"

func TestParse(t *testing.T) {
	if d, err := Digit("7"); err != nil || d != 7 {
		t.Errorf("Digit(7) = %d, %v", d, err)
	}
	if _, err := Digit("x"); err == nil {
		t.Error("Digit(x): no error")
	}
	if s, err := DigitSum("123"); err != nil || s != 6 {
		t.Errorf("DigitSum = %d, %v", s, err)
	}
	if Describe(nil) != "ok" {
		t.Error("Describe(nil)")
	}
	if Vowels("héllo wörld") != 1 {
		t.Errorf("Vowels = %d", Vowels("héllo wörld"))
	}
}
