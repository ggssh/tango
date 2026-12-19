package reachableerr

// Run is verified, and calls Work, which go2lean cannot translate: that is an
// error, because Run reaches it.
//
//lean:ensures true
func Run(c chan int) {
	Work(c)
}

func Work(c chan int) {
	go func() { c <- 1 }()
}

// Other cannot be translated either, but nothing verified reaches it.
func Other(c chan int) {
	go func() { c <- 2 }()
}
