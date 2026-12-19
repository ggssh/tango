package progress

import "testing"

func TestProgress(t *testing.T) {
	if p, ok := ParseProgress("1/2"); p != "1/2" || !ok {
		t.Errorf("ParseProgress(1/2) = %q, %v", p, ok)
	}
	if _, ok := ParseProgress("3/2"); ok {
		t.Error("3/2 is valid")
	}
	if _, ok := ParseProgress("0/0"); ok {
		t.Error("0/0 is valid")
	}
	if _, ok := ParseProgress("50"); ok {
		t.Error("50 is valid")
	}
	if got := RecoverIndexFromNodeName("node(3:x)"); got != 3 {
		t.Errorf("RecoverIndexFromNodeName = %d", got)
	}
	if got := RecoverIndexFromNodeName("node"); got != -1 {
		t.Errorf("RecoverIndexFromNodeName = %d", got)
	}
}
