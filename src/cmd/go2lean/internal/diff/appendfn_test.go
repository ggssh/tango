package diff

import (
	"fmt"
	"strings"
)

// The append functions that append to their parameter before they return
// it (issue #121): p = append(p, …), any number of times, in a branch or a
// loop, then return p. The case calls the append function with the result
// in the same variable, a = add(a), where a is a new local, a local copy of
// a field, a parameter, a new local with a copy, or a new local with a
// name for a part of it. After the call, the case writes or appends to a,
// or to the other name, and then reads both. The bodies of the append
// function also read p after the append, keep a second name for p, store p
// in a field, or read p in a function literal. The slices have room to
// append, so that an append in Go writes the memory of the caller's slice.
// Each case that go2lean accepts must give the same results in Go and in
// Lean.

// awTypes are the helpers of the cases: a digest of all the elements of a
// slice, so that a case sees a write to any element.
const awTypes = `
// allI and allP give a digest of all the elements of a slice (issue #121).
func allI(s []int) int {
	n := len(s)
	for _, v := range s {
		n = (n*10 + v) % 1000000007
	}
	return n
}

func allP(s []*N) int {
	n := len(s)
	for _, v := range s {
		n = (n*10 + v.x) % 1000000007
	}
	return n
}
`

// awBody is a body of the append function add(u *T, p S) S.
type awBody struct {
	name string
	// body gives the statements of the body, with x and y two new
	// elements; extra gives more declarations, with %s for the name of
	// the case.
	body  func(k spreadKind, x, y string) string
	extra func(k spreadKind, x string) string
	// accepted: go2lean must accept some of the cases. rejected: it must
	// accept none (Go and Lean can differ).
	accepted, rejected bool
}

var awBodies = []awBody{
	// The form of #94, for comparison.
	{name: "ret", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\treturn append(p, " + x + ")\n"
	}},
	{name: "one", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tp = append(p, " + x + ")\n\treturn p\n"
	}},
	// Two appends, the second reads p.
	{name: "two", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tp = append(p, " + x + ")\n\tp = append(p, p[0], " + y + ")\n\treturn p\n"
	}},
	{name: "spread", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tp = append(p, " + x + ")\n\tp = append(p, p...)\n\treturn p\n"
	}},
	{name: "branch", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tif len(p) > 1 {\n\t\tp = append(p, " + x + ")\n\t}\n\treturn append(p, " + y + ")\n"
	}},
	{name: "loop", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tfor range 3 {\n\t\tp = append(p, " + x + ")\n\t}\n\treturn p\n"
	}},
	// Another append function on p.
	{name: "chain", accepted: true, body: func(k spreadKind, x, y string) string {
		return "\tp = g_%s(p)\n\tp = append(p, " + y + ")\n\treturn p\n"
	}, extra: func(k spreadKind, x string) string {
		return "func g_%s(p " + k.typ + ") " + k.typ + " {\n\tp = append(p, " + x + ")\n\treturn p\n}\n\n"
	}},
	// A second name for p that appends after the append to p: in Go the
	// two appends write the same element.
	{name: "copy", rejected: true, body: func(k spreadKind, x, y string) string {
		return "\tq := p\n\tp = append(p, " + x + ")\n\tq = append(q, " + y + ")\n\treturn append(p, q[len(q)-1])\n"
	}},
	// A second name for p that only reads.
	{name: "copyread", body: func(k spreadKind, x, y string) string {
		return "\tq := p\n\tp = append(p, " + x + ")\n\treturn append(p, q[0])\n"
	}},
	// p kept in a field before or after the append.
	{name: "store", rejected: true, body: func(k spreadKind, x, y string) string {
		return "\tu." + k.field + " = p\n\tp = append(p, " + x + ")\n\treturn p\n"
	}},
	{name: "storeafter", body: func(k spreadKind, x, y string) string {
		return "\tp = append(p, " + x + ")\n\tu." + k.field + " = p\n\treturn p\n"
	}},
	// A function literal reads p, and p changes after it is made.
	{name: "closure", rejected: true, body: func(k spreadKind, x, y string) string {
		return "\tf := func() int { return len(p) }\n\tp = append(p, " + x + ")\n\tu.n.x = f()\n\treturn p\n"
	}},
	// The same, made after the appends.
	{name: "closureafter", body: func(k spreadKind, x, y string) string {
		return "\tp = append(p, " + x + ")\n\tf := func() int { return len(p) }\n\tu.n.x = f()\n\treturn p\n"
	}},
}

// awCaller is where the case keeps the slice a that it gives to the
// append function, and the other name for its memory ("" if none).
type awCaller struct {
	name string
	// make gives the parameters (after t, u *T), the statements before
	// the call, and the other name.
	make func(k spreadKind) (params, pre, other string)
}

var awCallers = []awCaller{
	{"new", func(k spreadKind) (string, string, string) {
		return "", "\ta := " + k.mk + "\n", ""
	}},
	{"local", func(k spreadKind) (string, string, string) {
		return "", "\ta := t." + k.field + "\n", "t." + k.field
	}},
	{"param", func(k spreadKind) (string, string, string) {
		return ", a " + k.typ, "", ""
	}},
	{"copy", func(k spreadKind) (string, string, string) {
		return "", "\ta := " + k.mk + "\n\tc := a\n", "c"
	}},
	{"part", func(k spreadKind) (string, string, string) {
		return "", "\ta := " + k.mk + "\n\tc := a[:1]\n", "c"
	}},
}

// awUses are the uses after the call: none, a write or an append to a, a
// write or an append to the other name.
var awUses = []string{"none", "wa", "ga", "wo", "go"}

func awCases() []aliasCase {
	var out []aliasCase
	for _, k := range spreadKinds {
		x, y, all := "4", "5", "allI"
		if k.name == "ptr" {
			x, y, all = "&N{x: 4}", "&N{x: 5}", "allP"
		}
		read := func(e string) string { return all + "(" + e + ")" }
		for _, b := range awBodies {
			for _, c := range awCallers {
				params, pre, other := c.make(k)
				for _, use := range awUses {
					if other == "" && (use == "wo" || use == "go") {
						continue
					}
					name := strings.Join([]string{"aw", k.name, b.name, c.name, use}, "_")
					var src strings.Builder
					fmt.Fprintf(&src, "package aliasgen\n\n")
					if b.extra != nil {
						fmt.Fprintf(&src, b.extra(k, x), name)
					}
					body := b.body(k, x, y)
					if strings.Contains(body, "%s") {
						body = fmt.Sprintf(body, name)
					}
					fmt.Fprintf(&src, "func add_%s(u *T, p %s) %s {\n%s}\n\n", name, k.typ, k.typ, body)
					fmt.Fprintf(&src, "func case_%s(t, u *T%s) int {\n%s\ta = add_%s(u, a)\n", name, params, pre, name)
					switch use {
					case "wa":
						fmt.Fprintf(&src, "\t%s\n", k.write("a", "8"))
					case "ga":
						fmt.Fprintf(&src, "\t%s\n", k.grow("a"))
					case "wo":
						fmt.Fprintf(&src, "\t%s\n", k.write(other, "9"))
					case "go":
						fmt.Fprintf(&src, "\t%s\n", k.grow(other))
					}
					ro := "0"
					if other != "" {
						ro = read(other)
					}
					fmt.Fprintf(&src, "\treturn %s + 7*%s\n}\n\n", read("a"), ro)
					fmt.Fprintf(&src, "func Case_%s() (int, int, int, int) {\n\tt := newT()\n\tu := newT()\n", name)
					args, dig := "t, u", "0"
					if params != "" {
						fmt.Fprintf(&src, "\ta := %s\n", k.mk)
						args += ", a"
						dig = k.dig("a")
					}
					fmt.Fprintf(&src, "\tr := case_%s(%s)\n\treturn r, digest(t), digest(u), %s\n}\n", name, args, dig)
					out = append(out, aliasCase{name, src.String()})
				}
			}
		}
	}
	return out
}
