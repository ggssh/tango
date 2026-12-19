package translate

// Definitions for contracts: //lean:def (issue #90, PLAN.md 8.66).
//
// A contract about the heap needs facts that the contract language cannot
// say well: that a list is a doubly linked list, that a cache keeps a node
// of its list for each key of its map. The programmer names such a fact
// with a Go function and gives its meaning in Lean:
//
//	// ok tells if l is a doubly linked list.
//	//
//	//lean:def h.heapNode.dlist Node.next Node.prev (Heap.at! h l).head none ∧
//	//lean:def   (Heap.at! h l).n.toInt = (List.nodes h l).length
//	func (l *List) ok() bool { … }
//
// The lines after //lean:def are the body of a Lean definition with the
// name of the function (List.ok), the heap h of the package (if it has
// marked types) and the parameters of the function. If the body names h0,
// the definition also takes the heap at the call, h0, and only a
// postcondition can call it: it says how the heap changed. A contract
// calls it as Go code calls the function, l.ok(), and reads the heap of the
// contract: the heap now, or the heap at the call in old(…). The translator
// does not translate the Go body, and the code cannot call the function:
// the Lean definition is what it means in a contract (docs/trust.md).
//
// The parameters have the types of the model (an int is an Int64), and an
// argument is a variable, a field of one, a constant, nil, old(…) of one,
// or a call of a definition with a result that is not a bool or an
// integer. A []*T of a marked type T is a list of addresses,
// _root_.List (Ref T), as Store.reach gives: its argument is a call of a
// definition. The result is a Prop for a bool, an Int for an integer (the
// integers of contracts), the list of addresses for a []*T, and for
// another type, the type of the Lean body (Lean infers it).

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// leanDef is a function with //lean:def.
type leanDef struct {
	fd   *ast.FuncDecl
	obj  *types.Func
	text []string // the lines of the Lean body
}

// defDirective gives the lines of the Lean body of a //lean:def function,
// or nil if fd has none. The text of each line is kept with its spaces
// after the first, so that the Lean body keeps its layout.
func (t *translator) defDirective(fd *ast.FuncDecl) []string {
	if fd.Doc == nil {
		return nil
	}
	var lines []string
	found := false
	for _, c := range fd.Doc.List {
		rest, ok := strings.CutPrefix(c.Text, "//lean:def")
		if !ok || (rest != "" && rest[0] != ' ') {
			continue
		}
		found = true
		rest = strings.TrimPrefix(rest, " ")
		if strings.TrimSpace(rest) != "" {
			lines = append(lines, strings.TrimRight(rest, " \t"))
		}
	}
	if !found {
		return nil
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

// collectDef records fd if it has //lean:def, and tells if it has. The
// other directives of a definition are errors.
func (t *translator) collectDef(fd *ast.FuncDecl) bool {
	lines := t.defDirective(fd)
	if lines == nil {
		return false
	}
	obj, ok := t.info.Defs[fd.Name].(*types.Func)
	if !ok {
		return false
	}
	if t.leanDefs == nil {
		t.leanDefs = map[*types.Func]*leanDef{}
	}
	d := &leanDef{fd: fd, obj: obj, text: lines}
	t.leanDefs[obj] = d
	for _, dir := range t.directives(fd.Doc) {
		if dir.kind != "def" {
			t.errorf(dir.pos, "//lean:%s is not permitted on a //lean:def function: it is a definition for contracts, and go2lean does not translate its body", dir.kind)
		}
	}
	sig := obj.Type().(*types.Signature)
	switch {
	case strings.TrimSpace(strings.Join(lines, "")) == "":
		t.errorf(fd.Pos(), "//lean:def needs the Lean body of the definition after it, such as //lean:def (Heap.at! h p).n > 0")
	case sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0:
		t.unsupportedIn(fd, "//lean:def on a generic function", heapIssue)
	case sig.Results().Len() != 1:
		t.errorf(fd.Pos(), "a //lean:def function needs one result: it is a value in a contract")
	case sig.Variadic():
		t.unsupportedIn(fd, "//lean:def on a function with a ... parameter", heapIssue)
	}
	if t.hasHeapTypes() {
		for _, p := range allParams(sig) {
			if p.Name() == "h" || p.Name() == "h0" {
				t.errorf(p.Pos(), "a parameter of a //lean:def function cannot be named %s: h is the heap in its Lean body, and h0 the heap at the call", p.Name())
			}
		}
	}
	return true
}

// hasHeapTypes tells if the package has types marked //lean:heap.
func (t *translator) hasHeapTypes() bool {
	found := false
	for _, f := range t.files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range g.Specs {
				if ts, ok := s.(*ast.TypeSpec); ok {
					if obj, ok := t.info.Defs[ts.Name].(*types.TypeName); ok && heapNamed(obj.Type()) != nil {
						found = true
					}
				}
			}
		}
	}
	return found
}

// defType gives the Lean type of the result of a //lean:def function ("":
// Lean infers it from the body), and its kind in a contract.
func (t *translator) defType(ty types.Type) (string, specKind) {
	switch {
	case isBool(ty):
		return "Prop", kProp
	case isInteger(ty):
		return "Int", kInt
	}
	if l := t.defList(ty); l != "" {
		return l, kList
	}
	return "", kOther
}

// defList gives _root_.List (Ref T) for a []*T of a marked type T, or "".
func (t *translator) defList(ty types.Type) string {
	if s, ok := types.Unalias(ty).(*types.Slice); ok {
		if tn := heapPtrElem(s.Elem()); tn != nil {
			return "_root_.List (Ref " + t.typeRef(tn.Obj().Name()) + ")"
		}
	}
	return ""
}

// defParamType gives the Lean type of a parameter of a //lean:def
// function: the type of the model, or the list of addresses for a []*T.
func (t *translator) defParamType(ty types.Type, at ast.Node) string {
	if l := t.defList(ty); l != "" {
		return l
	}
	return t.leanType(ty, at)
}

// usesOld tells if the Lean body of a definition names h0, the heap at the
// call.
func (d *leanDef) usesOld() bool { return d.names("h0") }

// usesHeap tells if the Lean body of a definition names h, the heap.
func (d *leanDef) usesHeap() bool { return d.names("h") || d.usesOld() }

// names tells if the Lean body names the variable w: w as a word, not
// after a dot (x.h is a field).
func (d *leanDef) names(w string) bool {
	for _, l := range d.text {
		for i := 0; i+len(w) <= len(l); i++ {
			if l[i:i+len(w)] == w && (i == 0 || (!isLeanIdentByte(l[i-1]) && l[i-1] != '.')) &&
				(i+len(w) == len(l) || !isLeanIdentByte(l[i+len(w)])) {
				return true
			}
		}
	}
	return false
}

func isLeanIdentByte(c byte) bool { return isIdentByte(c) || c == '\'' || c == '!' || c == '?' }

// leanDefsText gives the Lean definitions of the //lean:def functions, in
// the order of the source, after the structures and the heap.
func (t *translator) leanDefsText() string {
	var defs []*leanDef
	for _, d := range t.leanDefs {
		defs = append(defs, d)
	}
	sortDefs(t, defs)
	var b strings.Builder
	for _, d := range defs {
		sig := d.obj.Type().(*types.Signature)
		if sig.Results().Len() != 1 || sig.TypeParams().Len() > 0 || sig.RecvTypeParams().Len() > 0 || sig.Variadic() {
			continue
		}
		pos := t.fset.Position(d.fd.Pos())
		recv := ""
		if sig.Recv() != nil {
			recv = fmt.Sprintf("(%s %s) ", sig.Recv().Name(), types.TypeString(sig.Recv().Type(), t.qualifier))
		}
		fmt.Fprintf(&b, "\n/-- `func %s%s%s` (%s:%d), a definition for contracts (`//lean:def`). -/\n", recv, d.fd.Name.Name,
			strings.TrimPrefix(types.TypeString(sig, t.qualifier), "func"), filepath.Base(pos.Filename), pos.Line)
		t.ns = recvNamed(sig)
		fmt.Fprintf(&b, "def %s", t.funcLeanName(d.obj))
		if t.hasState() && d.usesHeap() {
			fmt.Fprintf(&b, " (h : %s)", t.memName())
			if d.usesOld() {
				fmt.Fprintf(&b, " (h0 : %s)", t.memName())
			}
		}
		for i, p := range allParams(sig) {
			n := p.Name()
			if n == "" || n == "_" {
				n = fmt.Sprintf("arg%d", i)
			}
			fmt.Fprintf(&b, " (%s : %s)", leanName(n), t.defParamType(p.Type(), d.fd))
		}
		rt, _ := t.defType(sig.Results().At(0).Type())
		t.ns = nil
		if rt != "" {
			fmt.Fprintf(&b, " : %s", rt)
		}
		b.WriteString(" :=\n")
		for _, l := range d.text {
			b.WriteString("  " + l + "\n")
		}
	}
	return b.String()
}

// sortDefs puts the definitions in the order of the source.
func sortDefs(t *translator, defs []*leanDef) {
	less := func(a, b *leanDef) bool {
		pa, pb := t.fset.Position(a.fd.Pos()), t.fset.Position(b.fd.Pos())
		if pa.Filename != pb.Filename {
			return pa.Filename < pb.Filename
		}
		return pa.Offset < pb.Offset
	}
	for i := 1; i < len(defs); i++ {
		for j := i; j > 0 && less(defs[j], defs[j-1]); j-- {
			defs[j], defs[j-1] = defs[j-1], defs[j]
		}
	}
}

// checkDefUses rejects a use of a //lean:def function in code: it is a
// definition for contracts, and its Go body is not translated.
func (t *translator) checkDefUses(body ast.Node) {
	if len(t.leanDefs) == 0 || body == nil {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		var id *ast.Ident
		switch n := n.(type) {
		case *ast.Ident:
			id = n
		case *ast.SelectorExpr:
			id = n.Sel
		default:
			return true
		}
		if fn, ok := t.info.Uses[id].(*types.Func); ok && t.leanDefs[fn.Origin()] != nil {
			t.errorf(id.Pos(), "%s is a //lean:def function, a definition for contracts: the code cannot use it (go2lean does not translate its body)", fn.Name())
		}
		return true
	})
}

// defCall translates a call of a //lean:def function in a contract: the
// Lean definition, applied to the heap of the contract and the arguments.
func (c *specCtx) defCall(e *ast.CallExpr, d *leanDef) specVal {
	t := c.f.t
	sig := d.obj.Type().(*types.Signature)
	if sig.Results().Len() != 1 {
		return c.errorf("%s needs one result", d.obj.Name())
	}
	args := e.Args
	if sig.Recv() != nil {
		sel, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr)
		if !ok {
			return c.errorf("a method of //lean:def needs a receiver")
		}
		args = append([]ast.Expr{sel.X}, args...)
	}
	call := t.funcLeanName(d.obj)
	if !slices.Contains(c.f.defs, call) {
		c.f.defs = append(c.f.defs, call)
	}
	if t.hasState() && d.usesHeap() {
		h, ok := c.heap()
		if !ok {
			return specVal{kind: kOther}
		}
		call += " " + h
		if d.usesOld() {
			// The heap at the call too: only in a postcondition.
			if !c.ensures || c.old {
				return c.errorf("%s names h0, the heap at the call: only a //lean:ensures can call it, not in old(…)", d.obj.Name())
			}
			saved := c.old
			c.old = true
			h0, ok := c.heap()
			c.old = saved
			if !ok {
				return specVal{kind: kOther}
			}
			call += " " + h0
		}
	}
	ps := allParams(sig)
	if len(args) != len(ps) {
		return c.errorf("%s needs %d arguments", d.obj.Name(), len(ps))
	}
	for i, a := range args {
		if isNil(c.info, a) && t.defList(ps[i].Type()) != "" {
			call += " []" // a nil slice of addresses: the empty list
			continue
		}
		v, ok := c.defArg(a)
		if !ok {
			return specVal{kind: kOther}
		}
		if t.defList(ps[i].Type()) != "" && v.kind != kList {
			return c.errorf("the argument %d of %s is a list of addresses: give a call of a //lean:def function that gives one", i+1, d.obj.Name())
		}
		call += " " + atom(v.s)
	}
	rt, k := t.defType(sig.Results().At(0).Type())
	_ = rt
	return specVal{s: "(" + call + ")", kind: k}
}

// defArg translates an argument of a //lean:def function: the value of the
// model (an Int64, a Bool), not the value of the contract language (an
// Int, a Prop). So it is a variable, a field of one, a constant, nil,
// old(…) of one, or a call of a definition whose result is not a bool or
// an integer.
func (c *specCtx) defArg(a ast.Expr) (specVal, bool) {
	tv := c.info.Types[a]
	if tv.Value != nil {
		ty := c.f.t.leanType(tv.Type, a)
		switch tv.Value.Kind() {
		case constant.Bool:
			return specVal{s: strconv.FormatBool(constant.BoolVal(tv.Value)), kind: kOther}, true
		case constant.Int:
			return specVal{s: "(" + tv.Value.ExactString() + " : " + ty + ")", kind: kOther}, true
		case constant.String:
			return specVal{s: stringLit(constant.StringVal(tv.Value)), kind: kOther}, true
		}
	}
	ok := true
	ast.Inspect(a, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident, *ast.SelectorExpr, *ast.StarExpr, *ast.ParenExpr, *ast.BasicLit:
		case *ast.IndexExpr:
			return false // the index is a value of the contract language
		case *ast.CallExpr:
			if id, isID := ast.Unparen(n.Fun).(*ast.Ident); isID && id.Name == "lean_old" {
				return true
			}
			if d := c.defFunc(n); d != nil {
				if _, k := c.f.t.defType(d.obj.Type().(*types.Signature).Results().At(0).Type()); k == kProp || k == kInt {
					ok = false
				}
				return false
			}
			ok = false
		default:
			if _, isExpr := n.(ast.Expr); isExpr {
				ok = false
			}
		}
		return ok
	})
	if !ok {
		c.errorf("an argument of a //lean:def function is a variable, a field of one, a constant, nil, old(…) of one, or a call of a //lean:def function whose result is not a bool or an integer")
		return specVal{}, false
	}
	saved := c.raw
	c.raw = true
	v := c.expr(a)
	c.raw = saved
	return v, true
}

// defFunc gives the //lean:def function that e calls, or nil.
func (c *specCtx) defFunc(e *ast.CallExpr) *leanDef {
	if len(c.f.t.leanDefs) == 0 {
		return nil
	}
	var id *ast.Ident
	switch fn := ast.Unparen(e.Fun).(type) {
	case *ast.Ident:
		id = fn
	case *ast.SelectorExpr:
		id = fn.Sel
	default:
		return nil
	}
	fn, ok := c.info.Uses[id].(*types.Func)
	if !ok {
		if sel, ok2 := ast.Unparen(e.Fun).(*ast.SelectorExpr); ok2 {
			if s := c.info.Selections[sel]; s != nil {
				fn, ok = s.Obj().(*types.Func)
			}
		}
	}
	if !ok || fn == nil {
		return nil
	}
	return c.f.t.leanDefs[fn.Origin()]
}
