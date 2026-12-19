package translate

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

// Function values that live on (issue #91).
//
// A function value has the values of the variables that it uses, from the
// time it is made (closure.go). In Go it reads the memory behind them (the
// elements of a slice, the entries of a map, the value that a pointer
// points to) when it is called. The two agree while no code writes that
// memory between the two times. In the function that makes the value, the
// checks of closures and of copies see the writes. A function value in a
// struct field can live on after the function returns, and then the caller
// can write the memory: the function value must not hold the memory of a
// parameter or of a variable of the package when it goes to a place that
// lives on:
//
//   - a store into a field, an element or a map entry behind a parameter
//     or a variable of the package, or into a variable of the package;
//   - an argument of a call that keeps it: a function of the package whose
//     summary keeps the parameter, a function value, or a method of an
//     interface. A function of the standard library does not keep a
//     function value.
//
// A return of such a value is checked by the caller (checkFuncResult). A
// function value that a parameter holds was checked by the caller of this
// function, so a store of a parameter (`s.handler = h`) is not an error
// here: the summary of the function keeps the parameter, and the call is
// checked.

// checkFuncEscapes checks the stores and the calls of the body of f (see
// above).
func (f *funcCtx) checkFuncEscapes() {
	t := f.t
	if f.fd == nil || f.fd.Body == nil {
		return
	}
	fn, ok := t.info.Defs[f.fd.Name].(*types.Func)
	if !ok {
		return
	}
	s := f.facts()
	if s.flow == nil {
		s.flow = t.newShareFlow(f.fd, fn)
	}
	fl := s.flow
	params := allParams(fn.Type().(*types.Signature))
	report := func(e ast.Expr, held map[int]bool, what string) {
		var names []string
		for k := range held {
			switch {
			case k < 0:
				names = append(names, "a variable of the package")
			case k < len(params):
				names = append(names, params[k].Name())
			}
		}
		sort.Strings(names)
		t.unsupportedShared(e, "a function value that holds the memory of "+strings.Join(names, " and ")+", "+what+
			": in Go the function reads the memory when it is called, and the model reads it when the function value is made, and the caller can write it between (use a function value that holds new values)", RuleHeap)
	}
	check := func(e ast.Expr, what string) {
		if ty := t.typeOf(e); ty == nil || !holdsFunc(ty) {
			return
		}
		held := map[int]bool{}
		f.funcHeld(fl, e, held, map[*types.Var]bool{})
		for k := range held {
			if k >= 0 && k < len(params) && !mayShare(params[k].Type()) {
				// A parameter with no memory but its function values:
				// the caller checks them.
				delete(held, k)
			}
		}
		if len(held) > 0 {
			report(e, held, what)
		}
	}
	ast.Inspect(f.fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// A literal cannot write the variables around it
			// (checkClosure), so it stores nothing that lives on.
			return false
		case *ast.AssignStmt:
			if n.Tok != token.ASSIGN && n.Tok != token.DEFINE || len(n.Lhs) != len(n.Rhs) {
				return true
			}
			for i, l := range n.Lhs {
				if f.livesOn(fl, l) {
					check(n.Rhs[i], "stored in a place that lives on after the function")
				}
			}
		case *ast.CallExpr:
			if tv, ok := t.info.Types[n.Fun]; ok && tv.IsType() {
				return true
			}
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				if _, ok := t.info.Uses[id].(*types.Builtin); ok {
					return true // append: its result is stored or not
				}
			}
			callee, args, _ := t.callArgs(n)
			var sig *types.Signature
			if callee != nil {
				if callee.Pkg() == nil || callee.Pkg() != t.pkg && !t.isDep(callee.Pkg()) {
					return true // the standard library keeps no function value
				}
				sig = callee.Type().(*types.Signature)
				if sig.Recv() != nil && types.IsInterface(sig.Recv().Type()) {
					callee, sig = nil, nil
				}
			}
			for j, a := range args {
				kept := callee == nil
				if !kept {
					k := j
					if sig.Variadic() && k >= len(allParams(sig))-1 {
						k = len(allParams(sig)) - 1
					}
					kept = t.keeps(callee, k)
				}
				if kept {
					check(a, "given to a call that can keep it")
				}
			}
		}
		return true
	})
}

// livesOn tells whether the target l of an assignment is a place that can
// live on after the function: a variable of the package, or a field, an
// element or a map entry whose root is a variable of the package, or a
// parameter through a pointer, a slice or a map. A local, a field of a
// local, or a field of a struct parameter (a copy) is not one: the checks
// of locals and of results follow them.
func (f *funcCtx) livesOn(fl *shareFlow, l ast.Expr) bool {
	t := f.t
	if isBlank(l) {
		return false
	}
	id, _ := t.placeRoot(l)
	if id == nil {
		return true
	}
	v, _ := t.info.Uses[id].(*types.Var)
	if v == nil {
		return false // a new variable of :=
	}
	switch {
	case isGlobalVar(v):
		return true
	case fl.local(v):
		return false
	}
	return t.levels(l) > 0
}

// funcHeld adds to out the parameters (and -1 for a variable of the package
// or memory that the check cannot follow) whose memory the function values
// in the value of e hold: a function literal holds the memory of the
// variables around it that it uses, a method value the memory of its
// receiver, a literal the function values of its elements, a local the
// function values of the values that it takes, and the result of a call
// the memory of the arguments whose memory it can share. A function value
// read from a parameter or from a place that is not in a local holds
// nothing here: it was checked when it went there.
func (f *funcCtx) funcHeld(fl *shareFlow, e ast.Expr, out map[int]bool, busy map[*types.Var]bool) {
	t := f.t
	if ty := t.typeOf(e); ty != nil {
		if _, tuple := ty.(*types.Tuple); !tuple && !holdsFunc(ty) {
			return
		}
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		ast.Inspect(x.Body, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok {
				if v, ok := t.info.Uses[id].(*types.Var); ok && !v.IsField() && (v.Pos() < x.Pos() || v.Pos() >= x.End()) {
					fl.sharesVar(v, out, map[*types.Var]bool{})
				}
			}
			return true
		})
	case *ast.CompositeLit:
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				el = kv.Value
			}
			f.funcHeld(fl, el, out, busy)
		}
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			f.funcHeld(fl, x.X, out, busy)
		}
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		if sel, ok := x.(*ast.SelectorExpr); ok {
			if s, ok := t.info.Selections[sel]; ok && s.Kind() == types.MethodVal {
				fl.shares(sel.X, 0, out, map[*types.Var]bool{}) // a method value holds x
				return
			}
		}
		id, _ := t.placeRoot(x)
		if id == nil {
			return
		}
		v, _ := t.info.Uses[id].(*types.Var)
		if v == nil {
			v, _ = t.info.Defs[id].(*types.Var)
		}
		if v == nil || busy[v] || !fl.local(v) {
			return
		}
		busy[v] = true
		for _, s := range fl.srcs[v] {
			f.funcHeld(fl, s.e, out, busy)
		}
	case *ast.CallExpr:
		if tv, ok := t.info.Types[x.Fun]; ok && tv.IsType() {
			if len(x.Args) == 1 {
				f.funcHeld(fl, x.Args[0], out, busy)
			}
			return
		}
		if t.isBuiltinAppend(x) {
			for _, a := range x.Args {
				f.funcHeld(fl, a, out, busy)
			}
			return
		}
		args, set := t.sharedArgs(x, 0)
		if set[-1] {
			out[-1] = true
		}
		for j, a := range args {
			if set[j] {
				fl.shares(a, 0, out, map[*types.Var]bool{})
			}
		}
	}
}
