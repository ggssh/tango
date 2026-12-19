package features

import "testing"

func TestFeatures(t *testing.T) {
	if v, c := Clamp(5, 0, 3); v != 3 || !c {
		t.Error("Clamp")
	}
	if Sign(-4) != -1 || Sign(0) != 0 || Sign(9) != 1 {
		t.Error("Sign")
	}
	if Move(Point{1, 2}) != (Point{2, 2}) {
		t.Error("Move")
	}
	if Widen(Rect{Max: Point{1, 1}}).Max.X != 2 {
		t.Error("Widen")
	}
	if a, b := Swap(1, 2); a != 2 || b != 1 {
		t.Error("Swap")
	}
	if Shadow(3) != 3 {
		t.Error("Shadow")
	}
	if Low8(0x1FF) != 0xFF {
		t.Error("Low8")
	}
	if SafeDiv(1, 0) || !SafeDiv(4, 2) {
		t.Error("SafeDiv")
	}
	if Sum3(1, 2, 3) != 6 {
		t.Error("Sum3")
	}
	if CountDown(5) != 5 || CountDown(5000) != 1000 {
		t.Error("CountDown")
	}
	_ = Bits(7)
}
