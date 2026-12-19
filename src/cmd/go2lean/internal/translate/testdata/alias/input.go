package alias

func F(a []int) int {
	b := a
	b[0] = 1
	return a[0]
}
