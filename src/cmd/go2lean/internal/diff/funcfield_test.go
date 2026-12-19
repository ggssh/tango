package diff

import (
	"fmt"
	"strings"
)

// Function values in struct fields (issue #91). A function literal or a
// method value uses some memory (a new int or slice, a parameter, a field
// through a pointer, a local copy of a field, a pointer, the receiver of a
// method), and goes into a field: of a local literal, of a local by an
// assignment, of a local that is then copied, of a struct behind a
// parameter, there through a setter, or into a struct that a helper
// returns. Then the case writes the memory
// that the function reads, or not, and calls the field. The caller writes
// the same memory again and calls the field once more if the field is
// behind its pointer. Each case that go2lean accepts must give the same
// results in Go and in Lean: the model gives the function the values that
// it uses when it is made, and Go reads them when it is called.

// ffTypes are the types and the helpers of the cases.
const ffTypes = `
// Op holds a function (issue #91).
type Op struct {
	name string
	f    func() int
}

// H holds an Op behind a pointer.
type H struct{ op Op }

func (s S) first() int { return at(s.items) }

func (n N) get() int { return n.x }

func setOp(h *H, f func() int) {
	h.op.f = f
}
`

// ffCapture is the memory that the function value uses.
type ffCapture struct {
	name   string
	params string // after t, u *T, h *H
	arg    string // the value of the parameter a in the caller
	dig    string // the digest of a
	pre    string // the statements before the function value
	fn     string // the function value
	write  string // a write of the memory that the function reads, in the case
	late   string // the same write in the caller, after the case, or ""
}

var ffCaptures = []ffCapture{
	{name: "int", pre: "\tn := 1\n", fn: "func() int { return n }", write: "n = 7"},
	{name: "new", pre: "\ts := mk()\n", fn: "func() int { return s[0] }", write: "s[0] = 7"},
	{name: "param", params: ", a []int", arg: "mk()", dig: "at(a)",
		fn: "func() int { return a[0] }", write: "a[0] = 7", late: "a[0] = 9"},
	{name: "field", fn: "func() int { return t.sl[0] }", write: "t.sl[0] = 7", late: "t.sl[0] = 9"},
	{name: "copy", pre: "\ts := t.sl\n", fn: "func() int { return s[0] }", write: "t.sl[0] = 7", late: "t.sl[0] = 9"},
	{name: "ptr", pre: "\tp := t.pt\n", fn: "func() int { return p.x }", write: "t.pt.x = 7", late: "t.pt.x = 9"},
	{name: "ptrparam", params: ", a *N", arg: "&N{x: 1}", dig: "ptx(a)",
		fn: "func() int { return a.x }", write: "a.x = 7", late: "a.x = 9"},
	{name: "method", pre: "\ts := t.st\n", fn: "s.first", write: "t.st.items[0] = 7", late: "t.st.items[0] = 9"},
	{name: "methodnew", pre: "\ts := S{items: mk()}\n", fn: "s.first", write: "s.items[0] = 7"},
	{name: "methodint", pre: "\tv := N{x: 1}\n", fn: "v.get", write: "v.x = 7"},
	{name: "methodparam", params: ", a S", arg: "S{items: mk()}", dig: "at(a.items)",
		fn: "a.first", write: "a.items[0] = 7", late: "a.items[0] = 9"},
}

// ffDest is where the function value goes: the statements that store g,
// the field to call, and whether the field is behind h, which the caller
// keeps. ret: a helper makes the struct and returns it.
type ffDest struct {
	name  string
	store func(g string) string
	call  string
	kept  bool
	ret   bool
}

var ffDests = []ffDest{
	{"lit", func(g string) string { return "o := Op{name: \"a\", f: " + g + "}" }, "o.f()", false, false},
	{"assign", func(g string) string { return "var o Op\n\to.f = " + g }, "o.f()", false, false},
	{"byvalue", func(g string) string { return "o := Op{f: " + g + "}\n\tc := o" }, "c.f()", false, false},
	{"field", func(g string) string { return "h.op = Op{f: " + g + "}" }, "h.op.f()", true, false},
	{"setter", func(g string) string { return "setOp(h, " + g + ")" }, "h.op.f()", true, false},
	{"ret", nil, "o.f()", false, true},
}

func ffCases() []aliasCase {
	var out []aliasCase
	for _, c := range ffCaptures {
		for _, d := range ffDests {
			for _, use := range []string{"none", "write"} {
				if d.ret && use == "write" && c.late == "" {
					continue // the memory is a local of the helper
				}
				name := strings.Join([]string{"ff", c.name, d.name, use}, "_")
				var b strings.Builder
				fmt.Fprintf(&b, "package aliasgen\n\n")
				if d.ret {
					fmt.Fprintf(&b, "func mk_%s(t *T%s) Op {\n%s\treturn Op{f: %s}\n}\n\n", name, c.params, c.pre, c.fn)
				}
				fmt.Fprintf(&b, "func case_%s(t, u *T, h *H%s) int {\n", name, c.params)
				if d.ret {
					args := "t"
					if c.params != "" {
						args += ", a"
					}
					fmt.Fprintf(&b, "\to := mk_%s(%s)\n", name, args)
				} else {
					b.WriteString(c.pre)
					fmt.Fprintf(&b, "\t%s\n", d.store(c.fn))
				}
				if use == "write" {
					fmt.Fprintf(&b, "\t%s\n", c.write)
				}
				fmt.Fprintf(&b, "\treturn %s\n}\n\n", d.call)
				fmt.Fprintf(&b, "func Case_%s() (int, int, int, int) {\n\tt := newT()\n\tu := newT()\n\th := &H{}\n", name)
				args, dig := "t, u, h", "0"
				if c.params != "" {
					fmt.Fprintf(&b, "\ta := %s\n", c.arg)
					args += ", a"
					dig = c.dig
				}
				fmt.Fprintf(&b, "\tr := case_%s(%s)\n", name, args)
				if d.kept && c.late != "" {
					// The caller writes the memory and calls the field
					// again: the function lives on in h.
					fmt.Fprintf(&b, "\t%s\n\tr = 100*r + h.op.f()\n", c.late)
				}
				fmt.Fprintf(&b, "\treturn r, digest(t), digest(u), %s\n}\n", dig)
				out = append(out, aliasCase{name, b.String()})
			}
		}
	}
	return out
}
