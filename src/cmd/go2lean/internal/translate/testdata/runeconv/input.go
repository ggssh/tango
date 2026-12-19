package runeconv

// string(x) of an integer that is not a rune: go vet warns, and go2lean
// rejects it.
func FromByte(b byte) string { return string(rune(b)) + string(b) }

// These are permitted.
func Ok(s string, r rune) string {
	rs := []rune(s)
	return string(rs) + string(r)
}
