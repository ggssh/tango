package nilreject

// The model has no nil slice that is different from an empty slice, and no
// nil function value that a program can tell from another.
func D(s []int) bool   { return s == nil }
func D2(s []int) bool  { return s != nil }
func E(f func()) bool  { return f == nil }
func E2(f func()) bool { return nil != f }

func Chan() chan int { return nil }
