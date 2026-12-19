package appendparam

// F appends to its parameter and does not return it: the append can write
// the memory of the caller's slice. (An append function that returns the
// parameter translates: issue #121.)
func F(a []int) int {
	a = append(a, 1)
	return len(a)
}
