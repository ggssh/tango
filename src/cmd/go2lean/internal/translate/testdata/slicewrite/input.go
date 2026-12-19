package slicewrite

func F(a []int) int {
	b := a[1:]
	a[1] = 5
	return b[0]
}
