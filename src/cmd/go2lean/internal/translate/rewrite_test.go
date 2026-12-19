package translate

import "testing"

func TestRewriteContract(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"x > 0", "x > 0"},
		{"a ==> b", "lean_implies(a, b)"},
		{"a ==> b ==> c", "lean_implies(a, lean_implies(b, c))"},
		{"forall i int :: 0 <= i && i < len(a) ==> a[i] > 0",
			"lean_forall(func(i int) bool { return lean_implies(0 <= i && i < len(a), a[i] > 0) })"},
		{"forall i, j :: i <= j ==> a[i] <= a[j]",
			"lean_forall(func(i, j int) bool { return lean_implies(i <= j, a[i] <= a[j]) })"},
		{"x > 0 && (exists i int :: a[i] == x)",
			"x > 0 && (lean_exists(func(i int) bool { return a[i] == x }))"},
		{"perm(a, old(a)) && len(a) == len(old(a))", "lean_perm(a, lean_old(a)) && len(a) == len(lean_old(a))"},
		{"bold(x)", "bold(x)"},
		// Literals are kept as they are (issue #111).
		{`strings.Index(s, "(") < 0 || old(x) > 0`, `strings.Index(s, "(") < 0 || lean_old(x) > 0`},
		{`f(s, ")", ',') ==> g("\"(,", '\'')`, `lean_implies(f(s, ")", ','), g("\"(,", '\''))`},
		{"h(`old(a, b))`, \"==>\")", "h(`old(a, b))`, \"==>\")"},
		{`forall i int :: s[i] != ':' || t == "::"`, `lean_forall(func(i int) bool { return s[i] != ':' || t == "::" })`},
	} {
		got, err := rewriteContract(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("rewriteContract(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}
