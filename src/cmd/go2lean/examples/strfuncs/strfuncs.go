// Package strfuncs has the library functions of package strings that take a
// function of a rune, for go2lean issue #45.
package strfuncs

import "strings"

// FirstSpace gives the byte index of the first space or tab, or -1. The
// function literal does not panic, and the contract says so.
//
//lean:ensures -1 <= result && result < len(s)
func FirstSpace(s string) int {
	return strings.IndexFunc(s, func(r rune) bool { return r == ' ' || r == '\t' })
}

// IndexWhere gives the byte index of the first rune where f is true, or -1.
// The caller must give an f that does not panic.
//
//lean:requires forall c rune :: returns(f(c))
//lean:ensures -1 <= result && result < len(s)
func IndexWhere(s string, f func(rune) bool) int {
	return strings.IndexFunc(s, f)
}

// HasDigit tells if s has an ASCII digit.
func HasDigit(s string) bool {
	return FirstDigit(s) >= 0
}

// FirstDigit gives the byte index of the first ASCII digit, or -1.
//
//lean:ensures -1 <= result && result < len(s)
func FirstDigit(s string) int {
	return strings.IndexFunc(s, func(r rune) bool { return '0' <= r && r <= '9' })
}

// LastDot gives the byte index of the last dot, or -1.
//
//lean:ensures -1 <= result && result < len(s)
func LastDot(s string) int {
	return strings.LastIndexFunc(s, func(r rune) bool { return r == '.' })
}

// LastNonASCII gives the byte index of the last rune that is not ASCII, or
// -1. A byte that is not valid UTF-8 is the rune U+FFFD, which is not ASCII.
//
//lean:ensures -1 <= result && result < len(s)
func LastNonASCII(s string) int {
	return strings.LastIndexFunc(s, func(r rune) bool { return r >= 0x80 })
}

// TrimNonASCII removes the runes that are not ASCII from the two ends of s.
//
//lean:ensures len(result) <= len(s)
func TrimNonASCII(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return r >= 0x80 })
}

// TrimDashes removes dashes from the two ends of s.
//
//lean:ensures len(result) <= len(s)
func TrimDashes(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return r == '-' })
}

// TrimLeadingZeros removes zeros from the start of s.
//
//lean:ensures len(result) <= len(s)
func TrimLeadingZeros(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool { return r == '0' })
}

// TrimTrailingDots removes dots from the end of s.
//
//lean:ensures len(result) <= len(s)
func TrimTrailingDots(s string) string {
	return strings.TrimRightFunc(s, func(r rune) bool { return r == '.' })
}

// DropDashes removes the dashes from s and puts a letter in upper case. The
// mapping drops a rune with a negative value.
//
//lean:requires len(s) < 2305843009213693952
//lean:ensures len(result) <= 4 * len(s)
func DropDashes(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' {
			return -1
		}
		if 'a' <= r && r <= 'z' {
			return r - 32
		}
		return r
	}, s)
}

// Words splits s at each comma or semicolon, with no empty word.
//
//lean:ensures len(result) <= len(s)
//lean:ensures forall i int :: 0 <= i && i < len(result) ==> len(result[i]) > 0
func Words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' })
}

// CountWords gives the number of words of Words.
//
//lean:ensures 0 <= result && result <= len(s)
func CountWords(s string) int {
	return len(Words(s))
}
