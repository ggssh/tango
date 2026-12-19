package maprange

func F(m map[int]int) int {
	n := 0
	for k := range m {
		delete(m, k)
		n++
	}
	return n
}
