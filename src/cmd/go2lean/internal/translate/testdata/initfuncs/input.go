package initfuncs

// kindOrder is filled by init from kinds, as in Argo CD.
var kindOrder = map[string]int{}

var kinds = []string{"Namespace", "Service", "Deployment"}

// squares has no initial value: init gives it one.
var squares []int

var total int

var limit = 4

// If init panics, Go stops before any function of the package runs.
func init() {
	if len(kinds) == 0 {
		panic("no kinds")
	}
	for i, k := range kinds {
		kindOrder[k] = i - len(kinds)
	}
}

func init() {
	squares = make([]int, 0, limit)
	for i := range limit {
		squares = append(squares, i*i)
	}
	for _, s := range squares {
		total += s
	}
	if total > 100 {
		return
	}
	kindOrder["Pod"] = total
}

// Order gives the order of a kind: 0 if it has none.
func Order(k string) int {
	return kindOrder[k]
}

// Square gives squares[i].
func Square(i int) int {
	return squares[i]
}

func Total() int { return total }
