package shapes

import "testing"

func TestShapes(t *testing.T) {
	if Kind(Rect{1, 2}) != 1 || Kind(Square{3}) != 2 || Kind(nil) != 0 {
		t.Error("Kind")
	}
	if s, ok := SideOf(Square{4}); !ok || s != 4 {
		t.Error("SideOf")
	}
	if _, ok := SideOf(Rect{}); ok {
		t.Error("SideOf(Rect)")
	}
	if UnitArea() != 1 {
		t.Error("UnitArea")
	}
}
