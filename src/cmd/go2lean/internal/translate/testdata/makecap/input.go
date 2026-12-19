package makecap

type IDs []string

func A(n, c int) []int          { return make([]int, n, c) }
func B(n int8, c uint16) []bool { return make([]bool, n, c) }
func C(n int) IDs               { return make(IDs, n, n+1) }
func D(n int) []int {
	s := make([]int, 0, n)
	s = append(s, 1)
	return s
}
func E() map[string]int { return make(map[string]int, 10) }
