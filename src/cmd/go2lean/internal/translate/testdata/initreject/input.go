package initreject

import "strconv"

// counts is written by init and by Inc: it changes after init (#134).
var counts = map[string]int{}

func init() {
	counts["a"] = 1
}

func Inc(k string) { counts[k]++ }

// names is filled by a function of the package.
var names []string

func init() {
	names = append(names, label(1))
}

func label(i int) string { return strconv.Itoa(i) }

// table is a constant; init writes it through a copy.
var table = map[string]int{"a": 1}

var view map[string]int

func init() {
	view = table
	view["b"] = 2
}

// grid is a constant; init writes it through a local copy.
var grid = []int{1, 2, 3}

func init() {
	g := grid
	g[0] = 9
}

// first and second share one map after init.
var first, second map[string]int

func init() {
	first = map[string]int{}
	second = first
	first["x"] = 1
}

// part is a part of base after init, and init writes base through it.
var base = []int{1, 2, 3}

var part []int

func init() {
	part = base[:2]
	part[0] = 5
}

// parsed has a call in its initial value.
var parsed, _ = strconv.Atoi("12")

func init() {
	parsed++
}

// size reads a variable that init writes.
var size = len(sizes)

var sizes = []int{}

func init() {
	sizes = append(sizes, 1)
}

func Read() int {
	return counts["a"] + len(names) + view["a"] + grid[0] + first["x"] + second["x"] + parsed + size + part[0] + base[0]
}
