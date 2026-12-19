// Package borrow passes a place to a call that writes it, for go2lean issue
// #85: a part of a slice, an element, a field and the address of a
// variable. The call gets the value at the place, and its final value goes
// back to the place, as in Go.
package borrow

// fill sets each element of a to v.
//
//lean:ensures len(a) == len(old(a))
//lean:ensures forall i int :: 0 <= i && i < len(a) ==> a[i] == v
func fill(a []int, v int) {
	//lean:invariant 0 <= i && i <= len(a) && len(a) == len(old(a))
	//lean:invariant forall k int :: 0 <= k && k < i ==> a[k] == v
	//lean:decreases len(a) - i
	for i := 0; i < len(a); i++ {
		a[i] = v
	}
}

// FillPart sets the elements i to j-1 of a to v. The others do not change.
//
//lean:requires 0 <= i && i <= j && j <= len(a)
//lean:ensures len(a) == len(old(a))
//lean:ensures forall k int :: i <= k && k < j ==> a[k] == v
//lean:ensures forall k int :: 0 <= k && k < len(a) && !(i <= k && k < j) ==> a[k] == old(a)[k]
func FillPart(a []int, i, j, v int) {
	fill(a[i:j], v)
}

// ZeroPrefix sets the first k elements of a to zero.
//
//lean:requires 0 <= k && k <= len(a)
//lean:ensures len(a) == len(old(a))
//lean:ensures forall i int :: 0 <= i && i < k ==> a[i] == 0
//lean:ensures forall i int :: k <= i && i < len(a) ==> a[i] == old(a)[i]
func ZeroPrefix(a []int, k int) {
	fill(a[:k], 0)
}

// Hist is a histogram.
type Hist struct {
	Bins []int
	Name string
}

// NewHist gives a histogram with four bins, each v: a field as the
// argument.
//
//lean:ensures len(result.Bins) == 4
//lean:ensures forall i int :: 0 <= i && i < 4 ==> result.Bins[i] == v
func NewHist(v int) Hist {
	h := Hist{Bins: make([]int, 4), Name: "h"}
	fill(h.Bins, v)
	return h
}

// FillRow sets each element of row i of rows to v: an element of a slice
// of slices.
//
//lean:requires 0 <= i && i < len(rows)
//lean:ensures len(rows) == len(old(rows))
//lean:ensures len(rows[i]) == len(old(rows)[i])
//lean:ensures forall k int :: 0 <= k && k < len(rows[i]) ==> rows[i][k] == v
func FillRow(rows [][]int, i, v int) {
	fill(rows[i], v)
}

// setTo writes v at p.
//
//lean:requires p != nil
//lean:ensures p != nil && *p == v
func setTo(p *int, v int) {
	*p = v
}

// Set writes v to a variable through its address.
//
//lean:ensures result == v
func Set(v int) int {
	x := 0
	setTo(&x, v)
	return x
}

// Counter counts.
type Counter struct {
	N int
}

// Add adds d to the counter.
//
//lean:requires c != nil && -1000000000 <= c.N && c.N <= 1000000000
//lean:requires -1000000000 <= d && d <= 1000000000
//lean:ensures c != nil && c.N == old(c).N + d
func (c *Counter) Add(d int) {
	c.N += d
}

// AddTwice calls a method with a pointer receiver on a value: Go takes the
// address of c.
//
//lean:requires -1000000 <= n && n <= 1000000 && -1000000 <= d && d <= 1000000
//lean:ensures result == n + 2*d
func AddTwice(n, d int) int {
	c := Counter{N: n}
	c.Add(d)
	c.Add(d)
	return c.N
}
