package heapcontract

// Node is a node of the heap.
//
//lean:heap
type Node struct {
	Val  int
	Next *Node
}

// big has a //lean:def body.
//
//lean:def (Heap.at! h p).Val > 10
func big(p *Node) bool { return p.Val > 10 }

// grew names h0: only an ensures can call it.
//
//lean:def (Heap.at! h p).Val > (Heap.at! h0 p).Val
func grew(p *Node) bool { return false }

// twice has another directive.
//
//lean:def True
//lean:requires p != nil
func twice(p *Node) bool { return true }

// empty has no body.
//
//lean:def
func empty(p *Node) bool { return true }

// pair has two results.
//
//lean:def (1, 2)
func pair(p *Node) (int, int) { return 1, 2 }

// named has a parameter h.
//
//lean:def True
func named(h *Node) bool { return true }

// above takes an integer.
//
//lean:def (Heap.at! h p).Val.toInt > k.toInt
func above(p *Node, k int) bool { return p.Val > k }

// UsesDef calls a definition in the code.
//
//lean:requires p != nil
func UsesDef(p *Node) bool {
	return big(p)
}

// OldInRequires calls a definition that names h0 in a requires.
//
//lean:requires grew(p)
func OldInRequires(p *Node) {
	p.Val++
}

// NotRaw gives a definition an argument that is not a variable.
//
//lean:ensures above(p, p.Val+1)
func NotRaw(p *Node) {
	p.Val = 11
}

// Measure uses length(p) of the heap in a contract.
//
//lean:ensures result == length(n)
func Measure(n *Node) int {
	return 0
}

// ReturnInLoop returns in a loop, and its contract reads the heap.
//
//lean:requires p != nil
//lean:ensures p.Val == 1
func ReturnInLoop(p *Node, k int) {
	p.Val = 1
	//lean:decreases k - i
	for i := 0; i < k; i++ {
		if i == 3 {
			return
		}
	}
}
