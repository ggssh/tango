package nilvalues

type Shape interface{ Area() int }
type Sq struct{ S int }

func (s Sq) Area() int { return s.S * s.S }

type Holder struct {
	E error
	M map[string]int
	P *Sq
}

func A() Shape       { return nil }
func B(s Shape) bool { return s == nil }
func C() []int       { return nil }
func F() func()      { return nil }
func G() *Sq         { return nil }
func H(x any) bool   { return x == nil }
func I() (r Shape) {
	r = nil
	return
}
func J() error { return nil }
func K() Holder {
	return Holder{E: nil, M: nil, P: nil}
}
func L(s Shape) Shape {
	if s != nil {
		return s
	}
	return nil
}
func M(x any) any {
	if x == nil {
		return nil
	}
	return x
}
func N() map[string]int { return nil }
func O() (int, error)   { return 0, nil }
