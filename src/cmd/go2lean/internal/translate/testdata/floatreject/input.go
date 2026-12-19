package floatreject

type P struct{ X float64 }

//lean:ensures true
func Key(m map[float64]int) int { return len(m) }

//lean:ensures true
func Equal(a, b P) bool { return a == b }

//lean:ensures true
func Arrays(a, b [2]float64) bool { return a == b }

//lean:ensures result == x
func InContract(x float64) float64 { return x }

//lean:requires x < 1
//lean:ensures true
func InRequires(x float64) float64 { return x }
