package strlitcontract

import "strings"

// Parentheses, commas and quotes in string and rune literals are not part
// of the contract's syntax (issue #111).

//lean:ensures strings.Index(s, "(") < 0 || result
func HasOpen(s string) bool {
	return strings.Index(s, "(") >= 0
}

//lean:ensures result == (strings.Index(s, ")") >= 0)
func HasClose(s string) bool {
	return strings.Index(s, ")") >= 0
}

//lean:ensures result ==> strings.HasPrefix(s, "\"(,")
func QuoteOpenComma(s string) bool {
	return strings.HasPrefix(s, "\"(,")
}

//lean:ensures result ==> strings.HasPrefix(s, `old(a, b))`)
func RawString(s string) bool {
	return strings.HasPrefix(s, `old(a, b))`)
}

//lean:requires len(s) > 0
//lean:ensures result == (s[0] == '(' || s[0] == ')' || s[0] == ',' || s[0] == '"' || s[0] == '\'')
func Punct(s string) bool {
	c := s[0]
	return c == '(' || c == ')' || c == ',' || c == '"' || c == '\''
}

//lean:ensures result ==> (forall i int :: 0 <= i && i < len(s) ==> s[i] != ':' && strings.Index(s, "::)") < 0)
func NoColon(s string) bool {
	//lean:invariant 0 <= i && i <= len(s)
	//lean:decreases len(s) - i
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return false
		}
	}
	return strings.Index(s, "::)") < 0
}

//lean:ensures result == (strings.Index(s, "==>") >= 0 || strings.Index(s, "forall i :: ,") >= 0)
func Arrow(s string) bool {
	return strings.Index(s, "==>") >= 0 || strings.Index(s, "forall i :: ,") >= 0
}
