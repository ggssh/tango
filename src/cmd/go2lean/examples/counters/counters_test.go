package counters

import "testing"

func TestCounters(t *testing.T) {
	start := Calls()
	if got := Next(); got != start+1 || Calls() != start+1 {
		t.Errorf("Next() = %d, Calls() = %d, want %d", got, Calls(), start+1)
	}
	if Double(4) != 8 || Double(4) != 8 || doubles[4] != 8 {
		t.Error("Double(4) != 8")
	}
	Forget()
	if len(doubles) != 0 {
		t.Error("Forget did not empty the cache")
	}
	if Limit("high") != 10 {
		t.Errorf("Limit(high) = %d, want 10 (from init)", Limit("high"))
	}
	SetLimit("high", 3)
	if Limit("high") != 3 {
		t.Errorf("Limit(high) = %d, want 3", Limit("high"))
	}
	if Peek() != 0 {
		t.Error("the stack is not empty")
	}
	Push(1)
	Push(2)
	if Peek() != 2 || top.next.Val != 1 {
		t.Error("Push does not put the value on top")
	}
}
