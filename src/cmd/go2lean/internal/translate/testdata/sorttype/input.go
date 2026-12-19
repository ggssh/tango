package sorttype

import "sort"

type Person struct {
	Name string
	Age  int
}

// byAge has Len and Swap in the standard form: sort.Sort uses it.
type byAge []Person

func (a byAge) Len() int           { return len(a) }
func (a byAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a byAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

// byName has a Less with an if statement, and Swap with the indexes in the
// other order.
type byName []Person

func (b byName) Len() int      { return len(b) }
func (b byName) Swap(x, y int) { b[y], b[x] = b[x], b[y] }
func (b byName) Less(x, y int) bool {
	if b[x].Name == b[y].Name {
		return b[x].Age < b[y].Age
	}
	return b[x].Name < b[y].Name
}

//lean:ensures len(p) == len(old(p)) && perm(p, old(p))
func ByAge(p []Person) {
	sort.Sort(byAge(p))
}

//lean:ensures len(p) == len(old(p)) && perm(p, old(p))
func ByName(p []Person) {
	sort.Stable(byName(p))
}
