package appendret

// Add is an append function for p.
func Add(p []int, x int) []int {
	return append(p, x)
}

// Good assigns the result to the same variable.
func Good(p []int) []int {
	q := []int{1}
	q = Add(q, 2)
	return Add(p, len(q))
}

// Bad keeps two names for memory that can be shared.
func Bad(p []int) int {
	q := Add(p, 1)
	return len(q)
}
