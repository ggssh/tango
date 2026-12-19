package stdcalls

import "unicode"

// IsIdentStart tells if r can start a Go identifier.
//
//lean:ensures 0 <= r && r <= 127 ==> result == ((65 <= r && r <= 90) || (97 <= r && r <= 122) || r == 95)
func IsIdentStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

// IsDecimal tells if r is a decimal digit.
//
//lean:ensures r <= 255 ==> result == (48 <= r && r <= 57)
func IsDecimal(r rune) bool {
	return unicode.IsDigit(r)
}

// IsBlank tells if r is white space.
//
//lean:ensures 0 <= r && r <= 255 ==> result == ((9 <= r && r <= 13) || r == 32 || r == 133 || r == 160)
func IsBlank(r rune) bool {
	return unicode.IsSpace(r)
}

// Upper maps r to upper case.
//
//lean:ensures 97 <= r && r <= 122 ==> result == r - 32
//lean:ensures r <= 127 && !(97 <= r && r <= 122) ==> result == r
func Upper(r rune) rune {
	return unicode.ToUpper(r)
}

// Lower maps r to lower case.
//
//lean:ensures 65 <= r && r <= 90 ==> result == r + 32
//lean:ensures r <= 127 && !(65 <= r && r <= 90) ==> result == r
func Lower(r rune) rune {
	return unicode.ToLower(r)
}

// Title maps r to title case.
func Title(r rune) rune {
	return unicode.To(unicode.TitleCase, r)
}

// Kind gives 1 for an upper case letter, 2 for a lower case letter, 3 for a
// number, 4 for another printable rune, and 0 for the other runes.
//
//lean:ensures 0 <= result && result <= 4
//lean:ensures 65 <= r && r <= 90 ==> result == 1
//lean:ensures 97 <= r && r <= 122 ==> result == 2
//lean:ensures 48 <= r && r <= 57 ==> result == 3
//lean:ensures 0 <= r && r < 32 ==> result == 0
func Kind(r rune) int {
	if unicode.IsUpper(r) {
		return 1
	}
	if unicode.IsLower(r) {
		return 2
	}
	if unicode.IsNumber(r) {
		return 3
	}
	if unicode.IsPrint(r) {
		return 4
	}
	return 0
}
