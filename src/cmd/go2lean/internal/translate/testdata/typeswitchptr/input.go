package typeswitchptr

type Node struct{ Next *Node }

func Set(p *Node, v any) int {
	p.Next = nil
	switch x := v.(type) {
	case int:
		return x
	}
	return 0
}
