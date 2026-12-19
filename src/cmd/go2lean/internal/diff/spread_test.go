package diff

import (
	"fmt"
	"strings"
)

// The appends of a slice (issue #94): a = append(a, b...), directly or
// through an append function (a = add(a, b), with add returning
// append(p, q...)). a is a new local, a local copy of a field, a field, an
// element or a parameter, and b is a itself, a part of a (a[1:], a[:1], or
// a name for the part), a parameter, a field of another struct, a new
// local, or a local copy of the field that a copies. The slices have room
// to append (mk), so that an append in Go writes the memory of the other
// name. After the append, the case writes or appends to a or to b, and then
// reads both. The elements are ints, or pointers: then the elements of a
// and b are the same nodes in Go. Each case that go2lean accepts must give
// the same results in Go and in Lean.

// spreadTypes are the helpers of the cases.
const spreadTypes = `
// mkP gives a new slice of pointers with room to append (issue #94).
func mkP() []*N {
	s := make([]*N, 2, 8)
	s[0] = &N{x: 1}
	s[1] = &N{x: 2}
	return s
}
`

// spreadKind is the element type of the slices.
type spreadKind struct {
	name  string
	typ   string
	mk    string
	field string // the field of T with this type
	elem  string // an element of a field of T with this type, or ""
	write func(x, v string) string
	grow  func(x string) string
	read  func(x string) string
	dig   func(x string) string // the digest of a parameter
}

var spreadKinds = []spreadKind{
	{name: "int", typ: "[]int", mk: "mk()", field: "sl", elem: "sls[0]",
		write: func(x, v string) string { return x + "[0] = " + v },
		grow:  func(x string) string { return x + " = append(" + x + ", 6)" },
		read:  func(x string) string { return x + "[0] + 10*" + x + "[len(" + x + ")-1] + 100*len(" + x + ")" },
		dig:   func(x string) string { return "at(" + x + ") + 10*at1(" + x + ")" }},
	{name: "ptr", typ: "[]*N", mk: "mkP()", field: "pts",
		write: func(x, v string) string { return x + "[0].x = " + v },
		grow:  func(x string) string { return x + " = append(" + x + ", &N{x: 6})" },
		read:  func(x string) string { return x + "[0].x + 10*" + x + "[len(" + x + ")-1].x + 100*len(" + x + ")" },
		dig:   func(x string) string { return "pt0(" + x + ") + 10*pt1(" + x + ")" }},
}

// spreadDest is the slice a that takes the append.
type spreadDest struct {
	name string
	// make gives the parameters (after t, u *T), the statements before,
	// and the place of a; ok is false if the kind has no such place.
	make func(k spreadKind) (params, pre, place string, ok bool)
}

var spreadDests = []spreadDest{
	{"new", func(k spreadKind) (string, string, string, bool) {
		return "", "\ta := " + k.mk + "\n", "a", true
	}},
	{"local", func(k spreadKind) (string, string, string, bool) {
		return "", "\ta := t." + k.field + "\n", "a", true
	}},
	{"field", func(k spreadKind) (string, string, string, bool) {
		return "", "", "t." + k.field, true
	}},
	{"elem", func(k spreadKind) (string, string, string, bool) {
		if k.elem == "" {
			return "", "", "", false
		}
		return "", "", "t." + k.elem, true
	}},
	{"param", func(k spreadKind) (string, string, string, bool) {
		return ", a " + k.typ, "", "a", true
	}},
}

// spreadSource is the slice b whose elements are appended.
type spreadSource struct {
	name string
	// make gives the parameters, the statements before the append, the
	// expression of b, and the name of b after it ("" if it has none).
	make func(k spreadKind, a string) (params, pre, expr, name string)
	// rejected: go2lean rejects each case (the test does not require one
	// that it accepts).
	rejected bool
}

var spreadSources = []spreadSource{
	{name: "self", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "", a, ""
	}},
	{name: "tail", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "", a + "[1:]", ""
	}},
	{name: "head", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "", a + "[:1]", ""
	}},
	// A name for a part of a, not used after the append: the alias is
	// the place a[:1] (issue #86).
	{name: "part", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "\tb := " + a + "[:1]\n", "b", ""
	}},
	// The same, used after the append: b has room to append over the
	// elements of a. The alias lives while a changes, so go2lean rejects
	// it.
	{name: "partlive", rejected: true, make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "\tb := " + a + "[:1]\n", "b", "b"
	}},
	{name: "param", make: func(k spreadKind, a string) (string, string, string, string) {
		return ", b " + k.typ, "", "b", "b"
	}},
	{name: "other", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "", "u." + k.field, "u." + k.field
	}},
	{name: "new", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "\tb := " + k.mk + "\n", "b", "b"
	}},
	// A copy of the field that a is or copies: b has the memory of a.
	{name: "copy", make: func(k spreadKind, a string) (string, string, string, string) {
		return "", "\tb := t." + k.field + "\n", "b", "b"
	}},
}

// spreadUses are the uses after the append: none, a write or an append to
// a, a write or an append to b.
var spreadUses = []string{"none", "wa", "ga", "wb", "gb"}

func spreadCases() []aliasCase {
	var out []aliasCase
	for _, k := range spreadKinds {
		for _, d := range spreadDests {
			aParams, aPre, a, ok := d.make(k)
			if !ok {
				continue
			}
			for _, s := range spreadSources {
				bParams, bPre, b, bName := s.make(k, a)
				for _, how := range []string{"direct", "ret"} {
					for _, use := range spreadUses {
						if bName == "" && (use == "wb" || use == "gb") {
							continue
						}
						name := strings.Join([]string{"sp", k.name, d.name, s.name, how, use}, "_")
						var src strings.Builder
						fmt.Fprintf(&src, "package aliasgen\n\n")
						stmt := a + " = append(" + a + ", " + b + "...)"
						if how == "ret" {
							fmt.Fprintf(&src, "func add_%s(p, q %s) %s {\n\treturn append(p, q...)\n}\n\n", name, k.typ, k.typ)
							stmt = a + " = add_" + name + "(" + a + ", " + b + ")"
						}
						fmt.Fprintf(&src, "func case_%s(t, u *T%s%s) int {\n%s%s\t%s\n", name, aParams, bParams, aPre, bPre, stmt)
						switch use {
						case "wa":
							fmt.Fprintf(&src, "\t%s\n", k.write(a, "8"))
						case "ga":
							fmt.Fprintf(&src, "\t%s\n", k.grow(a))
						case "wb":
							fmt.Fprintf(&src, "\t%s\n", k.write(bName, "7"))
						case "gb":
							fmt.Fprintf(&src, "\t%s\n", k.grow(bName))
						}
						rb := "0"
						if bName != "" {
							rb = k.read(bName)
						}
						fmt.Fprintf(&src, "\treturn 1000*(%s) + %s\n}\n\n", k.read(a), rb)
						fmt.Fprintf(&src, "func Case_%s() (int, int, int, int) {\n\tt := newT()\n\tu := newT()\n", name)
						args, dig := "t, u", []string{"0"}
						if aParams != "" {
							fmt.Fprintf(&src, "\ta := %s\n", k.mk)
							args += ", a"
							dig = append(dig, "100*("+k.dig("a")+")")
						}
						if bParams != "" {
							fmt.Fprintf(&src, "\tb := %s\n", k.mk)
							args += ", b"
							dig = append(dig, k.dig("b"))
						}
						fmt.Fprintf(&src, "\tr := case_%s(%s)\n\treturn r, digest(t), digest(u), %s\n}\n", name, args, strings.Join(dig, " + "))
						out = append(out, aliasCase{name, src.String()})
					}
				}
			}
		}
	}
	return out
}
