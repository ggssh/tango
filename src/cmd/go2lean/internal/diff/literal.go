package diff

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"strconv"
)

// literal reads the Go literal src as a value of type t, for go2lean refute.
// The literal is type-checked in the scope of the package pkg, so it can
// name the types and constants of the package (Span{Lo: 1}, Kind(3),
// MaxLen), but not those of the packages that it imports.
func literal(pkg *types.Package, src string, t types.Type) (value, error) {
	e, err := parser.ParseExpr(src)
	if err != nil {
		return value{}, fmt.Errorf("%s is not a Go expression: %v", src, err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if err := types.CheckExpr(token.NewFileSet(), pkg, token.NoPos, e, info); err != nil {
		if te, ok := err.(types.Error); ok {
			err = errors.New(te.Msg)
		}
		return value{}, fmt.Errorf("%s: %v%s", src, err, quoteHint(e, t))
	}
	c := &litConv{info: info}
	v, err := c.value(e, t)
	if err != nil {
		return value{}, fmt.Errorf("%s: %v%s", src, err, quoteHint(e, t))
	}
	return v, nil
}

// quoteHint reminds that a string literal needs its quotes, which the shell
// takes away unless they are quoted too.
func quoteHint(e ast.Expr, t types.Type) string {
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
		if _, lit := e.(*ast.BasicLit); lit || isIdent(e) {
			return ` (a string literal has quotes, which the shell keeps in '"..."')`
		}
	}
	return ""
}

func isIdent(e ast.Expr) bool {
	_, ok := e.(*ast.Ident)
	return ok
}

type litConv struct {
	info *types.Info
}

// value converts e to a value of type t: a constant, nil, a composite
// literal of a slice, an array, a map or a struct, or []byte("…").
func (c *litConv) value(e ast.Expr, t types.Type) (value, error) {
	e = ast.Unparen(e)
	tv := c.info.Types[e]
	if !assignable(tv, t) {
		return value{}, fmt.Errorf("%s has type %s, not %s", types.ExprString(e), tv.Type, types.TypeString(t, qualifier))
	}
	if tv.Value != nil {
		v, err := c.constant(tv.Value, t)
		if err != nil {
			return value{}, err
		}
		return named(t, v), nil
	}
	if tv.IsNil() {
		switch t.Underlying().(type) {
		case *types.Slice, *types.Map:
			return c.zero(t)
		}
		if isError(t) {
			return nilError, nil
		}
		return value{}, fmt.Errorf("nil of type %s", types.TypeString(t, qualifier))
	}
	switch x := e.(type) {
	case *ast.CompositeLit:
		return c.composite(x, t)
	case *ast.CallExpr:
		// []byte("abc"): a conversion of a string constant.
		if sl, ok := t.Underlying().(*types.Slice); ok && isByte(sl.Elem()) && len(x.Args) == 1 {
			if a := c.info.Types[x.Args[0]]; a.Value != nil && a.Value.Kind() == constant.String {
				return bytesValue(t, constant.StringVal(a.Value)), nil
			}
		}
	}
	return value{}, fmt.Errorf("%s is not a literal that go2lean refute can read (it reads constants, nil, composite literals and []byte(\"...\"))", types.ExprString(e))
}

// assignable tells if the expression with the type and value tv can be a
// value of type t. An untyped constant must have the kind of t; the
// conversion of the constant checks its range.
func assignable(tv types.TypeAndValue, t types.Type) bool {
	if tv.Type == nil {
		return false
	}
	if b, ok := tv.Type.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		if b.Kind() == types.UntypedNil {
			return true
		}
		u, ok := t.Underlying().(*types.Basic)
		if !ok {
			return false
		}
		switch {
		case b.Info()&types.IsBoolean != 0:
			return u.Info()&types.IsBoolean != 0
		case b.Info()&types.IsString != 0:
			return u.Info()&types.IsString != 0
		default:
			return u.Info()&types.IsNumeric != 0
		}
	}
	return types.AssignableTo(tv.Type, t)
}

// constant converts a constant to a value of the basic type under t.
func (c *litConv) constant(v constant.Value, t types.Type) (value, error) {
	u, ok := t.Underlying().(*types.Basic)
	if !ok {
		return value{}, fmt.Errorf("a constant is not a value of type %s", types.TypeString(t, qualifier))
	}
	switch {
	case u.Info()&types.IsBoolean != 0:
		return boolValue(constant.BoolVal(v)), nil
	case u.Info()&types.IsString != 0:
		return stringValue(constant.StringVal(v)), nil
	case u.Info()&types.IsFloat != 0:
		f, _ := constant.Float64Val(constant.ToFloat(v))
		if u.Kind() == types.Float32 {
			f32, _ := constant.Float32Val(constant.ToFloat(v))
			return float32Value(math.Float32bits(f32)), nil
		}
		return float64Value(math.Float64bits(f)), nil
	case u.Info()&types.IsInteger != 0:
		i := constant.ToInt(v)
		if i.Kind() != constant.Int {
			return value{}, fmt.Errorf("%s is not an integer", v)
		}
		bits := map[types.BasicKind]uint{types.Int8: 8, types.Int16: 16, types.Int32: 32, types.Uint8: 8, types.Uint16: 16, types.Uint32: 32}[u.Kind()]
		if bits == 0 {
			bits = 64
		}
		if u.Info()&types.IsUnsigned != 0 {
			n, exact := constant.Uint64Val(i)
			if !exact || n > math.MaxUint64>>(64-bits) {
				return value{}, fmt.Errorf("%s overflows %s", v, u.Name())
			}
			return intValue(u, strconv.FormatUint(n, 10)), nil
		}
		n, exact := constant.Int64Val(i)
		if !exact || n < math.MinInt64>>(64-bits) || n > math.MaxInt64>>(64-bits) {
			return value{}, fmt.Errorf("%s overflows %s", v, u.Name())
		}
		return intValue(u, strconv.FormatInt(n, 10)), nil
	}
	return value{}, fmt.Errorf("go2lean refute cannot read a value of type %s", types.TypeString(t, qualifier))
}

// composite converts a composite literal.
func (c *litConv) composite(x *ast.CompositeLit, t types.Type) (value, error) {
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array:
		var elem types.Type
		n := -1
		if a, ok := u.(*types.Array); ok {
			elem, n = a.Elem(), int(a.Len())
		} else {
			elem = u.(*types.Slice).Elem()
		}
		var es []value
		for _, el := range x.Elts {
			if _, ok := el.(*ast.KeyValueExpr); ok {
				return value{}, fmt.Errorf("an element with an index (%s): write each element in order", types.ExprString(el))
			}
			v, err := c.value(el, elem)
			if err != nil {
				return value{}, err
			}
			es = append(es, v)
		}
		for len(es) < n {
			z, err := c.zero(elem)
			if err != nil {
				return value{}, err
			}
			es = append(es, z)
		}
		return sliceValue(t, es), nil
	case *types.Map:
		var ks, vs []value
		for _, el := range x.Elts {
			kv := el.(*ast.KeyValueExpr)
			k, err := c.value(kv.Key, u.Key())
			if err != nil {
				return value{}, err
			}
			v, err := c.value(kv.Value, u.Elem())
			if err != nil {
				return value{}, err
			}
			ks, vs = append(ks, k), append(vs, v)
		}
		return mapValue(t, ks, vs), nil
	case *types.Struct:
		fs := make([]value, u.NumFields())
		set := make([]bool, u.NumFields())
		for i, el := range x.Elts {
			fi := i
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				name := kv.Key.(*ast.Ident).Name
				for j := 0; j < u.NumFields(); j++ {
					if u.Field(j).Name() == name {
						fi = j
					}
				}
				el = kv.Value
			}
			v, err := c.value(el, u.Field(fi).Type())
			if err != nil {
				return value{}, err
			}
			fs[fi], set[fi] = v, true
		}
		for i := range fs {
			if !set[i] {
				z, err := c.zero(u.Field(i).Type())
				if err != nil {
					return value{}, err
				}
				fs[i] = z
			}
		}
		return structValue(t, fs), nil
	}
	return value{}, fmt.Errorf("a composite literal of type %s", types.TypeString(t, qualifier))
}

// zero is the zero value of type t.
func (c *litConv) zero(t types.Type) (value, error) {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return named(t, boolValue(false)), nil
		case u.Info()&types.IsString != 0:
			return named(t, stringValue("")), nil
		}
		v, err := c.constant(constant.MakeInt64(0), t)
		return named(t, v), err
	case *types.Slice, *types.Array, *types.Struct:
		return c.composite(&ast.CompositeLit{}, t)
	case *types.Map:
		return mapValue(t, nil, nil), nil
	}
	if isError(t) {
		return nilError, nil
	}
	return value{}, fmt.Errorf("go2lean refute cannot make the zero value of type %s", types.TypeString(t, qualifier))
}
