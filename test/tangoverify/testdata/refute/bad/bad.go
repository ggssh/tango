package bad

// Inc is intentionally given a false contract for the refute test.
//
//lean:ensures result > 0
func Inc(n int) int {
	return n + 1
}
