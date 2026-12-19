package tags

// Both is declared in all the files of the package that go build uses.
func Both() int { return Which() }

func Loop(n int) int {
	for n > 0 {
		n--
	}
	return n
}
