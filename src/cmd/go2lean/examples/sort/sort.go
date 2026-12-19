// Package sort has insertion sort, for go2lean issue #3.
package sort

// InsertionSort sorts a in place.
//
//lean:ensures len(a) == len(old(a)) && perm(a, old(a))
//lean:ensures forall p, q int :: 0 <= p && p <= q && q < len(a) ==> a[p] <= a[q]
func InsertionSort(a []int) {
	//lean:invariant 1 <= i
	//lean:invariant len(a) == len(old(a)) && perm(a, old(a))
	//lean:invariant forall p, q int :: 0 <= p && p <= q && q < i && q < len(a) ==> a[p] <= a[q]
	//lean:decreases len(a) - i
	for i := 1; i < len(a); i++ {
		// a[0..j) and a[j..i] are sorted, and a[p] <= a[q] across j.
		//lean:invariant 0 <= j && j <= i && i < len(a)
		//lean:invariant len(a) == len(old(a)) && perm(a, old(a))
		//lean:invariant forall p, q int :: 0 <= p && p <= q && q < j ==> a[p] <= a[q]
		//lean:invariant forall p, q int :: j <= p && p <= q && q <= i ==> a[p] <= a[q]
		//lean:invariant forall p, q int :: 0 <= p && p < j && j < q && q <= i ==> a[p] <= a[q]
		//lean:decreases j
		for j := i; j > 0 && a[j-1] > a[j]; j-- {
			a[j-1], a[j] = a[j], a[j-1]
		}
	}
}
