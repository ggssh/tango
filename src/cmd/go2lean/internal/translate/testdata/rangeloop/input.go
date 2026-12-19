package rangeloop

// Sum adds the elements of a.
//
//lean:requires forall i int :: 0 <= i && i < len(a) ==> a[i] >= 0 && a[i] <= 1000
//lean:requires len(a) <= 1000
//lean:ensures  result >= 0
func Sum(a []int) int {
	s := 0
	//lean:invariant s >= 0 && s <= 1000 * i
	for i := range a {
		s += a[i]
	}
	return s
}

// Point has a method with a value receiver.
type Point struct{ X, Y int }

//lean:requires p.X <= 1000 && p.X >= -1000 && p.Y <= 1000 && p.Y >= -1000
//lean:ensures  result == p.X + p.Y
func (p Point) Sum() int {
	return p.X + p.Y
}
