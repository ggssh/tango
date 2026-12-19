package translate

import (
	"go/ast"
	"go/types"
	"strings"
)

// A generic function whose type parameters have constraints that are
// unions of exact types, such as [T string | []byte], is translated once for
// each combination of the types (an instance). The instance for string is
// F_string, and for []byte F_slice_byte. A call uses the instance of its
// type arguments.

// monoInst is one instance: the type of each type parameter.
type monoInst struct {
	subst  map[*types.TypeParam]types.Type
	suffix string
}

// unionTerms gives the types of a constraint that is a union of exact
// types, or nil.
func unionTerms(tp *types.TypeParam) []types.Type {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return nil
	}
	u, ok := iface.EmbeddedType(0).(*types.Union)
	if !ok {
		return nil
	}
	var out []types.Type
	for i := 0; i < u.Len(); i++ {
		if u.Term(i).Tilde() {
			return nil
		}
		out = append(out, u.Term(i).Type())
	}
	return out
}

// monoInstances gives the instances of a generic function whose type
// parameters all have union constraints, or nil.
func (t *translator) monoInstances(fn *types.Func) []monoInst {
	sig := fn.Type().(*types.Signature)
	tps := sig.TypeParams()
	if tps == nil || tps.Len() == 0 || sig.Recv() != nil {
		return nil
	}
	insts := []monoInst{{subst: map[*types.TypeParam]types.Type{}}}
	for i := 0; i < tps.Len(); i++ {
		terms := unionTerms(tps.At(i))
		if terms == nil {
			return nil
		}
		var next []monoInst
		for _, in := range insts {
			for _, ty := range terms {
				s := map[*types.TypeParam]types.Type{}
				for k, v := range in.subst {
					s[k] = v
				}
				s[tps.At(i)] = ty
				next = append(next, monoInst{subst: s, suffix: joinSuffix(in.suffix, typeSuffix(ty))})
			}
		}
		insts = next
	}
	return insts
}

func joinSuffix(a, b string) string {
	if a == "" {
		return b
	}
	return a + "_" + b
}

// typeSuffix gives a name part for a type: string, slice_byte.
func typeSuffix(ty types.Type) string {
	s := types.TypeString(ty, func(*types.Package) string { return "" })
	r := strings.NewReplacer("[]", "slice_", "*", "ptr_", "[", "_", "]", "_", " ", "_", ".", "_")
	return strings.Trim(r.Replace(s), "_")
}

// substType gives a type with the type parameters of the instance that is
// translated now.
func (t *translator) substType(ty types.Type) types.Type {
	if tp, ok := ty.(*types.TypeParam); ok {
		if s, ok := t.typeSubst[tp]; ok {
			return s
		}
	}
	return ty
}

// callInstance gives the name suffix of the instance that a call of a
// generic function with union constraints uses, or "".
func (t *translator) callInstance(c *ast.CallExpr, fn *types.Func) string {
	if t.monoInstances(fn) == nil {
		return ""
	}
	var id *ast.Ident
	switch x := ast.Unparen(c.Fun).(type) {
	case *ast.Ident:
		id = x
	case *ast.IndexExpr:
		id, _ = x.X.(*ast.Ident)
	case *ast.IndexListExpr:
		id, _ = x.X.(*ast.Ident)
	}
	if id == nil {
		return ""
	}
	inst, ok := t.info.Instances[id]
	if !ok {
		return ""
	}
	suffix := ""
	for i := 0; i < inst.TypeArgs.Len(); i++ {
		suffix = joinSuffix(suffix, typeSuffix(t.substType(inst.TypeArgs.At(i))))
	}
	return suffix
}
