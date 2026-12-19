package translate

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
)

// checkMutexUse rejects the uses of a mutex that are wrong in every run of
// a function, in one goroutine (issue #59).
//
// A sync.Mutex and a sync.RWMutex have no state in the model (sys.go): the
// calls do nothing. In Go, a second Lock of a mutex that the goroutine holds
// waits forever (a deadlock), and an Unlock of a mutex that is not locked is
// a fatal error that ends the program: no recover catches it. So a proof
// that a function returns would be wrong for such a function. The state of
// a mutex when the function starts is not known (a caller can hold it), but
// after a Lock or an Unlock in the function it is. checkMutexUse follows the
// statements of the body and records an error for:
//
//   - a Lock or an RLock of a mutex that the function locked (Lock), and a
//     Lock of a mutex that it read-locked (RLock): a deadlock;
//   - an Unlock or an RUnlock of a mutex that the function unlocked
//     (Unlock), an Unlock of a mutex that it read-locked, and an RUnlock of
//     a mutex that it locked: a fatal error;
//   - a return where a deferred Unlock (or RUnlock) runs on a mutex that the
//     function unlocked: a fatal error.
//
// The state is followed through blocks and both branches of an if; after a
// loop, a switch or a select, a mutex that it uses is not known, and so is a
// mutex after the two branches of an if give it two states. A use through
// another function (a helper that locks, or a caller that holds the lock) is
// not found: docs/trust.md has this limit, and the differential test
// (internal/diff, TestLockMisuse) shows it.
func (f *funcCtx) checkMutexUse(body *ast.BlockStmt) {
	if body == nil {
		return
	}
	w := &mutexWalk{f: f}
	if st := w.stmts(body.List, mutexState{locks: map[string]lockState{}, deferred: map[string]string{}}); st.live() {
		w.atReturn(st, body.Rbrace)
	}
}

// lockState is what the function knows of a mutex.
type lockState int

const (
	lockUnknown lockState = iota
	lockHeld              // the function locked it (Lock)
	lockRHeld             // the function read-locked it (RLock)
	lockFree              // the function unlocked it (Unlock)
)

// mutexState is the state of the mutexes at a point of the body. locks is
// nil after a return (no path goes on).
type mutexState struct {
	locks    map[string]lockState
	deferred map[string]string // the method of a deferred call: "Unlock" or "RUnlock"
}

func (s mutexState) live() bool { return s.locks != nil }

func (s mutexState) clone() mutexState {
	return mutexState{locks: maps.Clone(s.locks), deferred: maps.Clone(s.deferred)}
}

// merge gives the state after two paths: what both know.
func merge(a, b mutexState) mutexState {
	if !a.live() {
		return b
	}
	if !b.live() {
		return a
	}
	out := mutexState{locks: map[string]lockState{}, deferred: map[string]string{}}
	for k, v := range a.locks {
		if b.locks[k] == v {
			out.locks[k] = v
		}
	}
	for k, v := range a.deferred {
		if b.deferred[k] == v {
			out.deferred[k] = v
		}
	}
	return out
}

type mutexWalk struct {
	f *funcCtx
}

// mutexOp gives the mutex (as its Go text, such as "c.mu") and the method
// of a call of Lock, Unlock, RLock or RUnlock, or ok false.
func (w *mutexWalk) mutexOp(e ast.Expr) (key, method string, ok bool) {
	c, isCall := ast.Unparen(e).(*ast.CallExpr)
	if !isCall {
		return "", "", false
	}
	sel, isSel := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !isSel {
		return "", "", false
	}
	fn := w.f.t.callee(c)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "sync" {
		return "", "", false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return "", "", false
	}
	_, rname, _ := sysNamed(sig.Recv().Type())
	if rname != "Mutex" && rname != "RWMutex" {
		return "", "", false
	}
	switch fn.Name() {
	case "Lock", "Unlock", "RLock", "RUnlock":
	default:
		return "", "", false
	}
	if !mutexPath(sel.X) {
		return "", "", false
	}
	return types.ExprString(sel.X), fn.Name(), true
}

// mutexPath tells if e names one mutex in each evaluation: a variable, or
// fields and pointers from a variable (mu, c.mu, (*p).mu). An index (a[i].mu)
// or a call can name another mutex each time.
func mutexPath(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return mutexPath(x.X)
	case *ast.StarExpr:
		return mutexPath(x.X)
	case *ast.UnaryExpr:
		return x.Op == token.AND && mutexPath(x.X)
	}
	return false
}

// stmts follows a list of statements and gives the state after them.
func (w *mutexWalk) stmts(list []ast.Stmt, st mutexState) mutexState {
	for _, s := range list {
		if !st.live() {
			return st
		}
		st = w.stmt(s, st)
	}
	return st
}

func (w *mutexWalk) stmt(s ast.Stmt, st mutexState) mutexState {
	switch s := s.(type) {
	case *ast.ExprStmt:
		if key, m, ok := w.mutexOp(s.X); ok {
			w.op(s.X, key, m, st)
		}
	case *ast.DeferStmt:
		if key, m, ok := w.mutexOp(s.Call); ok && (m == "Unlock" || m == "RUnlock") {
			st.deferred[key] = m
		}
	case *ast.ReturnStmt:
		w.atReturn(st, s.Pos())
		return mutexState{}
	case *ast.BlockStmt:
		return w.stmts(s.List, st)
	case *ast.LabeledStmt:
		return w.stmt(s.Stmt, st)
	case *ast.IfStmt:
		then := w.stmts(s.Body.List, st.clone())
		els := st.clone()
		if s.Else != nil {
			els = w.stmt(s.Else, els)
		}
		return merge(then, els)
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		// The body runs any number of times, or one of the cases runs: the
		// mutexes that it uses are not known in it or after it. A second
		// Lock in one run of the body is still found.
		used := w.used(s)
		inner := st.clone()
		for k := range used {
			delete(inner.locks, k)
		}
		ast.Inspect(s, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BlockStmt:
				w.stmts(n.List, inner.clone())
				return false
			case *ast.CaseClause:
				w.stmts(n.Body, inner.clone())
				return false
			case *ast.CommClause:
				w.stmts(n.Body, inner.clone())
				return false
			}
			return true
		})
		for k := range used {
			delete(st.locks, k)
		}
	}
	return st
}

// used gives the mutexes that a statement locks or unlocks.
func (w *mutexWalk) used(s ast.Stmt) map[string]bool {
	used := map[string]bool{}
	ast.Inspect(s, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			if key, _, ok := w.mutexOp(e); ok {
				used[key] = true
			}
		}
		return true
	})
	return used
}

// op records an error for a call of a method of a mutex that is wrong in its
// state, and changes the state.
func (w *mutexWalk) op(at ast.Expr, key, method string, st mutexState) {
	t := w.f.t
	s := st.locks[key]
	switch method {
	case "Lock":
		switch s {
		case lockHeld:
			t.errorf(at.Pos(), "a second Lock of %s, which this function locked (in Go the goroutine waits for itself forever: a deadlock; the model of a mutex has no state)", key)
		case lockRHeld:
			t.errorf(at.Pos(), "a Lock of %s, which this function read-locked (in Go the goroutine waits for itself forever: a deadlock; the model of a mutex has no state)", key)
		}
		st.locks[key] = lockHeld
	case "RLock":
		if s == lockHeld {
			t.errorf(at.Pos(), "an RLock of %s, which this function locked (in Go the goroutine waits for itself forever: a deadlock; the model of a mutex has no state)", key)
		}
		st.locks[key] = lockRHeld
	case "Unlock":
		switch s {
		case lockFree:
			t.errorf(at.Pos(), "an Unlock of %s, which this function unlocked (in Go a fatal error ends the program: unlock of unlocked mutex; the model of a mutex has no state)", key)
		case lockRHeld:
			t.errorf(at.Pos(), "an Unlock of %s, which this function read-locked (in Go a fatal error ends the program: Unlock of unlocked RWMutex; use RUnlock)", key)
		}
		st.locks[key] = lockFree
	case "RUnlock":
		switch s {
		case lockFree:
			t.errorf(at.Pos(), "an RUnlock of %s, which this function unlocked (in Go a fatal error ends the program: RUnlock of unlocked RWMutex; the model of a mutex has no state)", key)
		case lockHeld:
			t.errorf(at.Pos(), "an RUnlock of %s, which this function locked (in Go a fatal error ends the program: RUnlock of unlocked RWMutex; use Unlock)", key)
		}
		// The function can hold more than one read lock: the count is not known.
		delete(st.locks, key)
	}
}

// atReturn records an error for a deferred Unlock or RUnlock that runs at a
// return on a mutex that the function unlocked.
func (w *mutexWalk) atReturn(st mutexState, at token.Pos) {
	for _, key := range slices.Sorted(maps.Keys(st.deferred)) {
		m, s := st.deferred[key], st.locks[key]
		var why string
		switch {
		case s == lockFree:
			why = "this function unlocked it"
		case m == "Unlock" && s == lockRHeld:
			why = "this function read-locked it, and did not lock it"
		case m == "RUnlock" && s == lockHeld:
			why = "this function locked it, and did not read-lock it"
		default:
			continue
		}
		w.f.t.errorf(at, "a return where the deferred %s of %s runs, but %s (in Go a fatal error ends the program; the model of a mutex has no state)", m, key, why)
	}
}
