package deferred

//lean:requires x >= 0 && x <= 100
//lean:ensures  result == x + 1
func Count(x int) int {
	defer note(x)
	if x == 0 {
		return 1
	}
	return x + 1
}

func note(x int) {
	_ = x
}
