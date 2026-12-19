package replacer

import "testing"

func TestReplacer(t *testing.T) {
	if got := Paren("a(b)c"); got != "abc" {
		t.Errorf("Paren: %q", got)
	}
	if got := Example(); got != "a &lt;b&gt; &amp;lt; c" {
		t.Errorf("Example: %q", got)
	}
	if got := EmptyFirst("X", "a", "1", "ab"); got != "X1XbX" {
		t.Errorf("EmptyFirst: %q", got)
	}
	if got := EmptyLast("a", "1", "X", "ab"); got != "1XbX" {
		t.Errorf("EmptyLast: %q", got)
	}
	if got := Overlap("aaa"); got != "111" {
		t.Errorf("Overlap: %q", got)
	}
	if got := Longer("aaa"); got != "21" {
		t.Errorf("Longer: %q", got)
	}
}
