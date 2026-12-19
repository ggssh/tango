package appends

import (
	"slices"
	"testing"
)

func TestAppends(t *testing.T) {
	if got := Concat([]int{1, 2}, []int{3}); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Concat = %v", got)
	}
	if got := Twice([]int{1, 2}); !slices.Equal(got, []int{1, 2, 1, 2}) {
		t.Errorf("Twice = %v", got)
	}
	var b Buf
	b.Write([]byte("ab"))
	b.WriteString("cd")
	if string(b.data) != "abcd" {
		t.Errorf("Buf = %q", b.data)
	}
	if got := Joined([]byte("ab"), "c"); string(got) != "abc" {
		t.Errorf("Joined = %q", got)
	}
	if got := AppendAll([]int{1}, 2, 3); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("AppendAll = %v", got)
	}
	if got := AppendKey([]byte("a."), "b"); string(got) != `a."b"` {
		t.Errorf("AppendKey = %q", got)
	}
	if got := AppendEntry(nil, "k", "v"); string(got) != `"k" = v` {
		t.Errorf("AppendEntry = %q", got)
	}
	if got := AppendKeys(nil, []string{"a", "b"}); string(got) != `"a"."b"` {
		t.Errorf("AppendKeys = %q", got)
	}
	if got := Table("t", "k", ""); string(got) != "[\"t\"]\n\"k\"" {
		t.Errorf("Table = %q", got)
	}
	if got := Rotated([]int{1, 2, 3}); !slices.Equal(got, []int{2, 3, 1}) {
		t.Errorf("Rotated = %v", got)
	}
}
