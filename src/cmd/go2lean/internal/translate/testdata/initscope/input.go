package initscope

var table = map[string]int{}

var other = map[string]int{}

func init() {
	table["a"] = 1
}

// This init uses a function of the package. Nothing that the contracts
// reach uses other, so it is left out, with other and Other.
func init() {
	other["b"] = helper()
}

func helper() int { return 2 }

//lean:ensures true
func Get() int { return table["a"] }

func Other() int { return other["b"] }
