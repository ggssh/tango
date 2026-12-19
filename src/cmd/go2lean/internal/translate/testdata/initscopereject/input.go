package initscopereject

var table = map[string]int{}

func init() {
	table["a"] = 1
}

// This init uses a function of the package, and writes table, which Get
// reads: it is an error.
func init() {
	table["b"] = helper()
}

func helper() int { return 2 }

//lean:ensures true
func Get() int { return table["a"] }
