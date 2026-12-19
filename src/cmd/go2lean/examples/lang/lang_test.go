package lang

import (
	"errors"
	"slices"
	"testing"
)

func TestMake(t *testing.T) {
	if got := Buffer(3, 10); len(got) != 3 {
		t.Errorf("Buffer = %v", got)
	}
	if got := WithSeven(2); !slices.Equal(got, []int{0, 0, 7}) {
		t.Errorf("WithSeven = %v", got)
	}
	for _, c := range [][2]int8{{-1, 5}, {5, 4}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("BufferAny(%d, %d) did not panic", c[0], c[1])
				}
			}()
			BufferAny(c[0], c[1])
		}()
	}
}

func TestNamed(t *testing.T) {
	if Red.Name() != "red" || Blue.Name() != "blue" || Color(9).Name() != "unknown" {
		t.Error("Name")
	}
	if Blue.Next() != Red || Red.Next() != Green {
		t.Error("Next")
	}
	if Cycle(0) != Red || Cycle(1) != Green || Cycle(3) != Red {
		t.Error("Cycle")
	}
	if FromInt(300) != 44 || ToInt(Blue) != 2 {
		t.Error("conversions")
	}
	if !Path("/a").IsAbs() || Path("a").IsAbs() || Path("").IsAbs() {
		t.Error("IsAbs")
	}
	if Path("a").Join("b") != "a/b" {
		t.Error("Join")
	}
	s := Stack{}.Push(1).Push(2)
	if s.Len() != 2 || s.Top() != 2 || PushTop(s, 9) != 9 {
		t.Error("Stack")
	}
	if TwiceCount("k") != 2 || TotalDemo() != 7 {
		t.Error("Counts, Total")
	}
}

func TestNil(t *testing.T) {
	if NilShape() != nil || AreaOr(nil, 7) != 7 || AreaOr(Square{3}, 7) != 9 {
		t.Error("Shape")
	}
	if AreaOrSquare(3, 7, false) != 9 || AreaOrSquare(3, 7, true) != 7 || !NilShapeIsNil() {
		t.Error("AreaOrSquare")
	}
	if len(NilSlice()) != 0 || NilMap() != nil || NilFunc() != nil {
		t.Error("nil values")
	}
	defer func() {
		if recover() == nil {
			t.Error("CallNil did not panic")
		}
	}()
	CallNil()
}

func TestAny(t *testing.T) {
	cases := []struct {
		x    any
		want int
	}{
		{nil, -1}, {5, 5}, {"abc", 3}, {true, 1}, {Pair{1, 2}, 3}, {Blue, 2},
		{errors.New("e"), 100}, {int8(1), 7}, {int16(1), 7}, {uint8(2), -2}, {1.5, -2},
	}
	for _, c := range cases {
		if got := Describe(c.x); got != c.want {
			t.Errorf("Describe(%v) = %d, want %d", c.x, got, c.want)
		}
	}
	if IntOr("x", 4) != 4 || IntOr(8, 4) != 8 || SumPair(Pair{2, 3}) != 5 || SumPair(1) != 0 {
		t.Error("IntOr, SumPair")
	}
	if Unbox(12) != 12 || Distinct() != 0 || len(BoxKinds(1, "a", Pair{}, Red)) != 6 {
		t.Error("Box")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("MustInt did not panic")
			}
		}()
		MustInt("x")
	}()
}

func TestError(t *testing.T) {
	if CodeOf(nil) != -1 || CodeOf(errors.New("x")) != -1 || CodeOf(CodeErr{4}) != 4 || RoundTrip(5) != 5 {
		t.Error("CodeOf")
	}
	if Classify(nil) != 0 || Classify(CodeErr{3}) != 3 || Classify(ErrNone) != -1 {
		t.Error("Classify")
	}
	if AsError(nil) != nil || AsError(1) != nil || AsError(ErrNone) != ErrNone || WrapErr(nil) != nil || WrapErr(ErrNone) == nil {
		t.Error("AsError, WrapErr")
	}
	if !IsError(CodeErr{1}) || IsError(3) || CodeThroughAny(6) != 6 {
		t.Error("IsError")
	}
}
