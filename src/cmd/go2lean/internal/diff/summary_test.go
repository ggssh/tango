package diff

import (
	"fmt"
	"strings"
)

// The summaries of functions (issue #88): a call of a helper that reads its
// pointer argument, writes it, keeps it (in a result, a struct in a result
// or a function literal), gives a new value, gives a place of it, or calls
// another helper that does one of these. The argument is &x, &w.k, the value
// receiver x of a method with a pointer receiver, a pointer parameter, or a
// new local pointer. After the call, the case writes through the argument
// or through the result, and then reads the argument, or both names.
// Each case that go2lean accepts must give the same results in Go and in
// Lean: a helper that keeps the pointer, or a result that is a second name
// for the argument, must not be taken as a copy.

// sumTypes are the types of the cases: the helper takes a *K.
const sumTypes = `
// K, B and W are the types of the summary cases (issue #88).
type K struct {
	x int
	s []int
}

type B struct{ k *K }

type W struct {
	k K
	n int
}
`

// sumHelper is a behaviour of the helper h(p *K): its result type, its
// body, and the helpers that it calls (with %s for the name of the case).
type sumHelper struct {
	name   string
	result string // the result type, with %s for the name of the case
	body   string // the body, with p the parameter and %s the name
	extra  string // more declarations, with %s for the name
	res    string // the kind of the result: int, ptr, slice, box, fn
}

var sumHelpers = []sumHelper{
	{name: "read", result: "int", body: "return p.x + 10*at(p.s)", res: "int"},
	{name: "write", result: "int", body: "p.x = 7\n\treturn 0", res: "int"},
	{name: "deep", result: "int", body: "p.s[0] = 7\n\treturn p.x", res: "int"},
	{name: "place", result: "*K", body: "return p", res: "ptr"},
	{name: "field", result: "[]int", body: "return p.s", res: "slice"},
	{name: "fresh", result: "*K", body: "return &K{x: p.x, s: mk()}", res: "ptr"},
	{name: "copy", result: "*K", body: "q := *p\n\treturn &q", res: "ptr"},
	{name: "box", result: "B", body: "return B{k: p}", res: "box"},
	{name: "closure", result: "func() int", body: "return func() int { return p.x }", res: "fn"},
	{name: "method", result: "func() int", body: "return p.v_%s", res: "fn",
		extra: "func (p *K) v_%s() int { return p.x }\n"},
	{name: "chainread", result: "int", body: "return g_%s(p)", res: "int",
		extra: "func g_%s(p *K) int { return p.x + 10*at(p.s) }\n"},
	{name: "chainplace", result: "*K", body: "return g_%s(p)", res: "ptr",
		extra: "func g_%s(p *K) *K { return p }\n"},
	{name: "chainwrite", result: "int", body: "g_%s(p)\n\treturn p.x", res: "int",
		extra: "func g_%s(p *K) { p.x = 7 }\n"},
	{name: "chainclosure", result: "func() int", body: "return g_%s(p)", res: "fn",
		extra: "func g_%s(p *K) func() int { return func() int { return p.x } }\n"},
}

// sumArg is how the case gives the pointer to the helper.
type sumArg struct {
	name  string
	pre   string // statements before the call
	call  string // the call, with %s for the name of the case
	orig  string // the place that the pointer names
	param bool   // the case has the parameter a *K
}

var sumArgs = []sumArg{
	{name: "addr", pre: "\tx := K{x: 1, s: mk()}\n", call: "h_%s(&x)", orig: "x"},
	{name: "field", pre: "\tw := W{k: K{x: 1, s: mk()}, n: 1}\n", call: "h_%s(&w.k)", orig: "w.k"},
	{name: "recv", pre: "\tx := K{x: 1, s: mk()}\n", call: "x.m_%s()", orig: "x"},
	{name: "param", call: "h_%s(a)", orig: "a", param: true},
	{name: "newptr", pre: "\tp := &K{x: 1, s: mk()}\n", call: "h_%s(p)", orig: "p"},
}

func sumCases() []aliasCase {
	var out []aliasCase
	for _, h := range sumHelpers {
		for _, a := range sumArgs {
			for _, mid := range []string{"none", "orig", "origdeep", "res"} {
				if mid == "res" && (h.res == "int" || h.res == "fn") {
					continue
				}
				// A read of both names sees each difference that a read
				// of the result alone sees; a read of the argument alone
				// is the case where the result is not used.
				for _, rd := range []string{"orig", "both"} {
					name := strings.Join([]string{"sm", h.name, a.name, mid, rd}, "_")
					out = append(out, aliasCase{name, sumCaseSrc(name, h, a, mid, rd)})
				}
			}
		}
	}
	return out
}

func sumCaseSrc(name string, h sumHelper, a sumArg, mid, rd string) string {
	n := func(s string) string { return strings.ReplaceAll(s, "%s", name) }
	var b strings.Builder
	fmt.Fprintf(&b, "package aliasgen\n\n")
	b.WriteString(n(h.extra))
	fmt.Fprintf(&b, "func h_%s(p *K) %s {\n\t%s\n}\n\n", name, n(h.result), n(h.body))
	fmt.Fprintf(&b, "func (p *K) m_%s() %s {\n\t%s\n}\n\n", name, n(h.result), n(h.body))
	params := ""
	if a.param {
		params = "a *K"
	}
	fmt.Fprintf(&b, "func case_%s(%s) int {\n", name, params)
	b.WriteString(n(a.pre))
	useRes := mid == "res" || rd != "orig"
	if useRes {
		fmt.Fprintf(&b, "\tr := %s\n", n(a.call))
	} else {
		fmt.Fprintf(&b, "\t%s\n", n(a.call))
	}
	switch mid {
	case "orig":
		fmt.Fprintf(&b, "\t%s.x = 5\n", a.orig)
	case "origdeep":
		fmt.Fprintf(&b, "\t%s.s[0] = 5\n", a.orig)
	case "res":
		switch h.res {
		case "ptr":
			b.WriteString("\tr.x = 6\n")
		case "slice":
			b.WriteString("\tr[0] = 6\n")
		case "box":
			b.WriteString("\tr.k.x = 6\n")
		}
	}
	readOrig := a.orig + ".x + 10*at(" + a.orig + ".s)"
	var readRes string
	switch h.res {
	case "int":
		readRes = "r"
	case "ptr":
		readRes = "r.x + 10*at(r.s)"
	case "slice":
		readRes = "at(r)"
	case "box":
		readRes = "r.k.x + 10*at(r.k.s)"
	case "fn":
		readRes = "r()"
	}
	switch rd {
	case "orig":
		fmt.Fprintf(&b, "\treturn %s\n}\n\n", readOrig)
	default:
		fmt.Fprintf(&b, "\treturn 100*(%s) + %s\n}\n\n", readRes, readOrig)
	}
	fmt.Fprintf(&b, "func Case_%s() (int, int) {\n", name)
	if a.param {
		fmt.Fprintf(&b, "\ta := &K{x: 1, s: mk()}\n\tr := case_%s(a)\n\treturn r, a.x + 10*at(a.s)\n}\n", name)
	} else {
		fmt.Fprintf(&b, "\treturn case_%s(), 0\n}\n", name)
	}
	return b.String()
}
