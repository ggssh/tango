package syncs

import "testing"

func TestCounter(t *testing.T) {
	var c Counter
	if got := c.Inc(); got != 1 {
		t.Errorf("Inc = %d", got)
	}
	c.Inc()
	if got := c.Get(); got != 2 {
		t.Errorf("Get = %d", got)
	}
}

func TestAtomics(t *testing.T) {
	if got := CountTo(5); got != 5 {
		t.Errorf("CountTo = %d", got)
	}
	if got := AddAll([]int32{1<<31 - 1, 1}); got != -1<<31 {
		t.Errorf("AddAll wraps: %d", got)
	}
	if got := Swap(3, 4); got != 3 {
		t.Errorf("Swap = %d", got)
	}
	if got := SwapNew(3, 4); got != 4 {
		t.Errorf("SwapNew = %d", got)
	}
	if !Claim(false) || Claim(true) {
		t.Error("Claim")
	}
	if CAS(1, 1, 9) != 9 || CAS(1, 2, 9) != 1 {
		t.Error("CAS")
	}
	if Total(3, 4) != 7 {
		t.Error("Total")
	}
	if !Cas(1, 1, 2) || Cas(1, 2, 3) {
		t.Error("Cas")
	}
}

func TestMap(t *testing.T) {
	if Remember("a", "a") != 1 || Remember("a", "b") != 0 {
		t.Error("Remember")
	}
	if Lookup() != 7 {
		t.Error("Lookup")
	}
	if Once("k", 1, 2) != 1 {
		t.Error("Once")
	}
	if Forget("k") {
		t.Error("Forget")
	}
	if Take("k", 5) != 5 {
		t.Error("Take")
	}
	if Types() != 2 {
		t.Error("Types")
	}
}
