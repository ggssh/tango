package translate

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The liveness analysis of the checks of shared memory (issue #87). It is
// on the text of the body, and it is conservative: a use that can run after
// a statement counts, also when the program cannot take that path.
//
//   - A use later in the text counts, other than a use in the else branch of
//     an if statement whose body holds the statement, when no loop is around
//     the statement.
//   - A loop around the statement that does not declare the variable runs
//     the statement again, so each use in the loop counts, the use in the
//     statement too.
//   - A function literal can run at any time, and more than one time: a use
//     in a literal that does not declare the variable counts, and a
//     statement in a literal is in a loop for a variable that the literal
//     does not declare.
//   - The receiver of a method value is read when the method value is
//     called (issue #91): a use there counts as a use in a literal.
//   - A goto can jump back: in a body with a goto, each use counts.
//
// The checks of copies (checkAliasing, localCopies, sharedCopies and the
// stores of checkStores) use these functions, and no other test of liveness.

// in tells whether the node x is in the node n.
func in(n, x ast.Node) bool {
	return n != nil && x != nil && n.Pos() <= x.Pos() && x.End() <= n.End()
}

// declares tells whether the node n declares the variable v.
func declares(n ast.Node, v *types.Var) bool {
	return n.Pos() <= v.Pos() && v.Pos() < n.End()
}

// loopsAround gives the loops around at that do not declare v, and the
// function literals around at that do not declare v: each runs at again.
func (f *funcCtx) loopsAround(v *types.Var, at ast.Node) []ast.Node {
	s := f.facts()
	var out []ast.Node
	for _, l := range s.loops {
		if in(l, at) && !declares(l, v) {
			out = append(out, l)
		}
	}
	for _, l := range s.lits {
		if in(l.Body, at) && !declares(l, v) {
			out = append(out, l)
		}
	}
	return out
}

// litOf gives the innermost function literal that holds n, or nil.
func (f *funcCtx) litOf(n ast.Node) *ast.FuncLit {
	var lit *ast.FuncLit
	for _, l := range f.facts().lits {
		if in(l.Body, n) && (lit == nil || in(lit, l)) {
			lit = l
		}
	}
	return lit
}

// inMethodValue tells whether n is in the receiver of a method value that
// is not called at once (issue #91): Go reads the memory of the receiver
// when the function is called, which can be at any time, as for a use in a
// function literal.
func (f *funcCtx) inMethodValue(n ast.Node) bool {
	for _, m := range f.facts().mvals {
		if in(m.X, n) {
			return true
		}
	}
	return false
}

// liveAfter tells whether the variable v can be read after the statement
// at. A variable of the package, or of a function around a literal, is
// always live.
func (f *funcCtx) liveAfter(v *types.Var, at ast.Node) bool {
	return f.live(v, at, false)
}

// liveAfterStore is liveAfter, but not counting the reads after a return
// that comes after at in a block around it: they do not run after at, as in
//
//	e := &Entry{…}
//	if t.root == nil {
//		t.root = &Node{entries: []*Entry{e}}
//		return
//	}
//	… e …
//
// This holds only if nothing between at and the return can leave the block
// another way: a break, a continue or a goto there (also in a nested
// statement) makes it liveAfter.
func (f *funcCtx) liveAfterStore(v *types.Var, at ast.Node) bool {
	return f.live(v, at, true)
}

func (f *funcCtx) live(v *types.Var, at ast.Node, early bool) bool {
	if v == nil || at == nil || f.fd == nil || f.fd.Body == nil || isGlobalVar(v) || !f.isLocalVar(v) && !f.isParamVar(v) {
		return true
	}
	s := f.facts()
	// The block whose return ends the path from at, if any.
	var block ast.Node
	var end token.Pos
	if early {
		block, end = f.returnAfter(at)
	}
	loops := f.loopsAround(v, at)
	if block != nil {
		// A loop around the block does not run at again: the return
		// leaves it.
		var inner []ast.Node
		for _, l := range loops {
			if in(block, l) {
				inner = append(inner, l)
			}
		}
		loops = inner
	}
	for _, id := range s.uses[v] {
		if s.setOnly[id] {
			continue
		}
		if s.gotos {
			return true
		}
		if in(at, id) {
			// The use in at itself runs again in a later pass.
			if len(loops) > 0 {
				return true
			}
			continue
		}
		// A use in a function literal that does not declare v can run
		// at any time.
		if lit := f.litOf(id); lit != nil && !declares(lit, v) {
			return true
		}
		if f.inMethodValue(id) {
			return true
		}
		if block != nil && (!in(block, id) || id.Pos() >= end) {
			continue // after the return
		}
		if id.Pos() >= at.End() {
			if len(loops) == 0 && f.otherBranch(at, id) {
				continue
			}
			return true
		}
		for _, l := range loops {
			if in(l, id) {
				return true
			}
		}
	}
	return false
}

// returnAfter gives the innermost block around at that has a return after
// the statement that holds at, and the end of that return. It gives nil if
// there is none, if at is in a function literal (a return there leaves
// only the literal), or if a break, a continue or a goto between at and
// the return can leave the block.
func (f *funcCtx) returnAfter(at ast.Node) (ast.Node, token.Pos) {
	s := f.facts()
	if f.litOf(at) != nil {
		return nil, token.NoPos
	}
	for child := at; child != nil; child = s.parent[child] {
		var list []ast.Stmt
		switch p := s.parent[child].(type) {
		case *ast.BlockStmt:
			list = p.List
		case *ast.CaseClause:
			list = p.Body
		case *ast.CommClause:
			list = p.Body
		case nil:
			return nil, token.NoPos
		}
		for _, st := range list {
			r, ok := st.(*ast.ReturnStmt)
			if !ok || st.Pos() < child.End() {
				continue
			}
			for _, j := range s.jumps {
				if j.Pos() >= at.End() && j.Pos() < r.Pos() {
					return nil, token.NoPos
				}
			}
			return s.parent[child], r.End() // the return reads too
		}
	}
	return nil, token.NoPos
}

// otherBranch tells whether n is in the else branch of an if statement
// whose body holds at, so that n does not run after at (other than in a
// loop around both, which the callers check).
func (f *funcCtx) otherBranch(at, n ast.Node) bool {
	s := f.facts()
	for p := s.parent[at]; p != nil; p = s.parent[p] {
		if is, ok := p.(*ast.IfStmt); ok && is.Else != nil && in(is.Body, at) && in(is.Else, n) {
			return true
		}
	}
	return false
}

// runsAfter tells whether the node n can run after the node at, for a
// copy at that names the memory of v: n is later in the text, or n and at
// are in a loop (or a function literal) that does not declare v. A node in
// a function literal that does not hold at runs after it when the literal
// is called; in a body with a goto, each node can.
func (f *funcCtx) runsAfter(v *types.Var, at, n ast.Node) bool {
	if f.fd == nil || f.fd.Body == nil {
		return true
	}
	s := f.facts()
	if s.gotos {
		return true
	}
	if lit := f.litOf(n); lit != nil && !in(lit, at) {
		return true
	}
	if f.inMethodValue(n) {
		return true
	}
	if n.Pos() >= at.End() {
		return true
	}
	return f.repeats(v, at, n)
}

// repeats tells whether at and n are in a loop (or a function literal) that
// does not declare v, so that n runs again after at.
func (f *funcCtx) repeats(v *types.Var, at, n ast.Node) bool {
	for _, l := range f.loopsAround(v, at) {
		if in(l, n) {
			return true
		}
	}
	return false
}
