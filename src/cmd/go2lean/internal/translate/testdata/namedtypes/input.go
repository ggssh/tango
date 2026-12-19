package namedtypes

type ID string
type Kind uint8
type IDs []string
type M map[string]int
type Grid [3]int

const (
	KindA Kind = iota
	KindB
	KindC
)

type Item struct {
	ID   ID
	Kind Kind
	Tags IDs
}

func (k Kind) String() string {
	switch k {
	case KindA:
		return "a"
	case KindB:
		return "b"
	}
	return "other"
}

func (id ID) Len() int { return len(id) }

func (id ID) get() string { return string(id) }

func (ids IDs) First() ID {
	if len(ids) == 0 {
		return ""
	}
	return ID(ids[0])
}

func (m M) Total() int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func Next(k Kind) Kind {
	if k == KindC {
		return KindA
	}
	return k + 1
}

func Convert(i int, s string) (Kind, ID, string, int) {
	k := Kind(i)
	id := ID(s)
	return k, id, string(id), int(k)
}

func Make(n, c int) IDs {
	ids := make(IDs, n, c)
	ids = append(ids, "x")
	return ids
}

func Use(m M, it Item) (int, bool) {
	m["a"] = 1
	return m.Total(), it.Kind == KindB
}
