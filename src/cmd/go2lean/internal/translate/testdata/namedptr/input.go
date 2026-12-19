package namedptr

type Stack []int

func (s *Stack) Push(x int) { *s = append(*s, x) }

func (s *Stack) Pop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	x := (*s)[len(*s)-1]
	return x, true
}

type Counts map[string]int

func (c Counts) Inc(k string) { c[k]++ }

type Name string

func (n *Name) Set(v string) { *n = Name(v) }

func Run() int {
	s := new(Stack)
	s.Push(1)
	s.Push(2)
	x, _ := s.Pop()
	c := Counts{}
	c.Inc("a")
	n := new(Name)
	n.Set("x")
	return x + c["a"] + len(*n)
}

type Node struct {
	Unused Name
	ID     Name
	Parent Name
}

type Link struct {
	ID     Name
	Name   Name
	Parent Name
}
