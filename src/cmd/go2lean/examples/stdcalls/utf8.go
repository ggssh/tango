// Package stdcalls calls the standard library packages unicode/utf8,
// unicode, math/bits and path. go2lean translates the first three from a
// copy of their Go source (std/), and the proofs use the proved contracts of
// the copies, so no model is trusted. path has Lean models with proved specs
// (lean/Go2Lean/Path.lean). The differential test runs these functions in Go
// and in Lean, so it compares each translation and model with the standard
// library.
package stdcalls

import "unicode/utf8"

// FirstRune decodes the first rune of s.
//
//lean:ensures 0 <= size && size <= 4 && size <= len(s)
//lean:ensures (len(s) > 0) == (size > 0)
func FirstRune(s string) (r rune, size int) {
	return utf8.DecodeRuneInString(s)
}

// FirstRuneOf decodes the first rune of p.
//
//lean:ensures 0 <= size && size <= 4 && size <= len(p)
func FirstRuneOf(p []byte) (r rune, size int) {
	return utf8.DecodeRune(p)
}

// LastRune decodes the last rune of s.
//
//lean:ensures 0 <= size && size <= len(s)
func LastRune(s string) (r rune, size int) {
	return utf8.DecodeLastRuneInString(s)
}

// LastRuneOf decodes the last rune of p.
//
//lean:ensures 0 <= size && size <= len(p)
func LastRuneOf(p []byte) (r rune, size int) {
	return utf8.DecodeLastRune(p)
}

// Runes counts the runes of s.
//
//lean:ensures 0 <= result && result <= len(s)
func Runes(s string) int {
	return utf8.RuneCountInString(s)
}

// RunesOf counts the runes of p.
//
//lean:ensures 0 <= result && result <= len(p)
func RunesOf(p []byte) int {
	return utf8.RuneCount(p)
}

// Width gives the number of bytes of the UTF-8 encoding of r, or -1.
//
//lean:ensures (result == -1) == (r < 0 || (55296 <= r && r <= 57343) || r > 1114111)
//lean:ensures result == -1 || (1 <= result && result <= 4)
func Width(r rune) int {
	return utf8.RuneLen(r)
}

// Encode writes the UTF-8 encoding of r to a new buffer, and gives its
// length.
//
//lean:ensures 1 <= result && result <= 4
func Encode(r rune) int {
	p := make([]byte, 4)
	return utf8.EncodeRune(p, r)
}

// AppendTwo appends the encoding of r two times to a new buffer, and gives
// the length.
//
//lean:ensures 2 <= result && result <= 8
func AppendTwo(r rune) int {
	var p []byte
	p = utf8.AppendRune(p, r)
	p = utf8.AppendRune(p, r)
	return len(p)
}

// IsValid tells if s is valid UTF-8, and p too.
//
//lean:ensures result || !result
func IsValid(s string, p []byte) bool {
	return utf8.ValidString(s) && utf8.Valid(p)
}

// IsValidRune tells if r is a valid Unicode code point.
//
//lean:ensures result == ((0 <= r && r < 55296) || (57343 < r && r <= 1114111))
func IsValidRune(r rune) bool {
	return utf8.ValidRune(r)
}

// Starts tells if b can start a rune, and if p and s start with a full rune.
//
//lean:ensures result || !result
func Starts(b byte, p []byte, s string) bool {
	return utf8.RuneStart(b) && utf8.FullRune(p) && utf8.FullRuneInString(s)
}
