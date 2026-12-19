package structmap

type Meta struct {
	Name   string
	Labels map[string]string
}

type Pod struct {
	Meta Meta
	N    int
}

func Count(p Pod) int { return p.N }
