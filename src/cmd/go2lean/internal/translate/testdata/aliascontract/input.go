package aliascontract

// Fill: the measure of the loop names the alias w, not the place a[i:j].
func Fill(a []int, i, j int) {
	w := a[i:j]
	//lean:decreases len(w) - k
	for k := 0; k < len(w); k++ {
		w[k] = 1
	}
}
