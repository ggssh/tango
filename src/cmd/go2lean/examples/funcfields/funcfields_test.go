package funcfields

import "testing"

func TestFuncFields(t *testing.T) {
	inc := Op{Name: "inc", Apply: func(x int) int { return x + 1 }}
	if got := Twice(inc, 1); got != 3 {
		t.Errorf("Twice = %d", got)
	}
	if got := Then(inc, Adder(10), 1); got != 12 {
		t.Errorf("Then = %d", got)
	}
	if got := AddTwice(3, 4); got != 10 {
		t.Errorf("AddTwice = %d", got)
	}
	if got := ClampOp(Range{Lo: 0, Hi: 5}, 9); got != 5 {
		t.Errorf("ClampOp = %d", got)
	}
	if got := CountTo(2, 5); got != 10 {
		t.Errorf("CountTo = %d", got)
	}
	if got := Copied(1, 2); got != 6 {
		t.Errorf("Copied = %d", got)
	}
	defer func() {
		if recover() == nil {
			t.Errorf("a call of a nil field did not panic")
		}
	}()
	var o Op
	o.Apply(1)
}
