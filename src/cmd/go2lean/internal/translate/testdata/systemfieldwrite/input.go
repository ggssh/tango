package systemfieldwrite

type node struct{ value int }

func worker() {
	var n node
	n.value = 3
}

//lean:system
func Main() {
	go worker()
}
