package reachable

type Box struct{ N int }

// Add is verified: Add and what it uses are translated.
//
//lean:requires 0 <= b.N && b.N <= 1000 && 0 <= x && x <= 1000
//lean:ensures result == b.N + x
func Add(b Box, x int) int {
	return double(b.N) - b.N + x
}

func double(n int) int { return n * 2 }

// None of the code below is used by a contract. It is left out if it does not
// translate, and without an error.

type Names chan string

func (n Names) Len() int { return len(n) }

var registry = map[string]int{}

func Work(c chan int) {
	go func() { c <- 1 }()
}

func UsesWork(c chan int) { Work(c) }

func UsesNames(n Names) int { return n.Len() }

// Square translates, so it is kept even though no contract uses it.
func Square(n int) int { return n * n }
