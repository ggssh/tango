package loop

// Sum adds 1 to s, n times.
//
//lean:requires n >= 0 && n <= 1000
//lean:ensures  result == n
func Sum(n int) int {
	s := 0
	//lean:invariant 0 <= i && i <= n && s == i
	//lean:decreases n - i
	for i := 0; i < n; i++ {
		s += 1
	}
	return s
}
