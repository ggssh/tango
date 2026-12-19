package replacermodels

import "strings"

// A package-level variable with strings.NewReplacer is a definition.
var paren = strings.NewReplacer("(", "", ")", "")

const dash = "-"

var dashes = strings.NewReplacer("_", dash, " ", dash)

func Local(s string) string {
	r := strings.NewReplacer("a", "1", "b", "2")
	return r.Replace(s)
}

func Copy(s string) string {
	r := strings.NewReplacer("a", "1")
	r2 := r
	return r2.Replace(s)
}

func Pkg(s string) string {
	return paren.Replace(s) + dashes.Replace(s)
}

func Inline(s, a, b string) string {
	return strings.NewReplacer(a, b, "", "x").Replace(s)
}

func Odd(s string) string {
	return strings.NewReplacer("a").Replace(s)
}

func Spread(s string, xs []string) string {
	return strings.NewReplacer(xs...).Replace(s)
}

func Param(r *strings.Replacer, s string) string {
	return r.Replace(s)
}

func Nil(s string) string {
	var r *strings.Replacer
	return r.Replace(s)
}
