package namedconvreject

type Name string

// string(r) of a rune is not the identity: it is the UTF-8 encoding of the
// rune. A contract has no model of it (issue #113 accepts only conversions
// between types with the same basic underlying type).
//
//lean:ensures string(result) == string(rune(b))
func Of(b byte) Name {
	return Name(string(rune(b)))
}
