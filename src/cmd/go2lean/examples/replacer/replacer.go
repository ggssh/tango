// Package replacer has strings.NewReplacer and Replace, for go2lean issue
// #116. A *strings.Replacer is a value of the model: the pairs of old and
// new strings. It can be a local, a package-level variable, or the receiver
// of an inline call. The differential test compares Replace with Go on
// random strings and pairs: pairs that overlap ("a" and "aa"), the same old
// string twice, and empty old strings.
package replacer

import "strings"

// paren removes parentheses, as argo-workflows generateNodeName does.
var paren = strings.NewReplacer("(", "", ")", "")

// escapes escapes HTML. "&" is first, but Replace does not read the new
// strings again, so "<" gives "&lt;" and not "&amp;lt;".
var escapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// Paren removes the parentheses of s.
//
//lean:requires len(s) < 1000000000000
//lean:ensures !strings.Contains(s, "(") && !strings.Contains(s, ")") ==> result == s
func Paren(s string) string {
	return paren.Replace(s)
}

// Escape escapes s for HTML.
//
//lean:requires len(s) < 1000000000000
//lean:ensures !strings.Contains(s, "&") && !strings.Contains(s, "<") && !strings.Contains(s, ">") ==> result == s
func Escape(s string) string {
	return escapes.Replace(s)
}

// Example is Escape on a constant: the proof computes the text.
//
//lean:ensures result == "a &lt;b&gt; &amp;lt; c"
func Example() string {
	return escapes.Replace("a <b> &lt; c")
}

// NoPairs is a Replacer with no pairs: it gives s.
//
//lean:requires len(s) < 1000000000000
//lean:ensures result == s
func NoPairs(s string) string {
	r := strings.NewReplacer()
	return r.Replace(s)
}

// One is a Replacer with one pair. With a non-empty old string, it is
// strings.ReplaceAll.
//
//lean:requires len(s) < 1000000000000 && len(new) < 1000
//lean:ensures !strings.Contains(s, old) ==> result == s
//lean:ensures old != "" ==> result == strings.ReplaceAll(s, old, new)
func One(old, new, s string) string {
	r := strings.NewReplacer(old, new)
	return r.Replace(s)
}

// Two is a Replacer with two pairs, inline.
//
//lean:requires len(s) < 1000000000000 && len(n1) < 1000 && len(n2) < 1000
//lean:ensures true
func Two(o1, n1, o2, n2, s string) string {
	return strings.NewReplacer(o1, n1, o2, n2).Replace(s)
}

// Three is a Replacer with three pairs.
//
//lean:requires len(s) < 1000000000000 && len(n1) < 1000 && len(n2) < 1000 && len(n3) < 1000
//lean:ensures true
func Three(o1, n1, o2, n2, o3, n3, s string) string {
	r := strings.NewReplacer(o1, n1, o2, n2, o3, n3)
	return r.Replace(s)
}

// EmptyFirst has an empty old string first: it matches at each position,
// and Go then looks for the other pair at the same position.
//
//lean:requires len(s) < 1000000000000 && len(e) < 1000 && len(new) < 1000
//lean:ensures true
func EmptyFirst(e, old, new, s string) string {
	return strings.NewReplacer("", e, old, new).Replace(s)
}

// EmptyLast has an empty old string last: it matches where the other pair
// does not.
//
//lean:requires len(s) < 1000000000000 && len(e) < 1000 && len(new) < 1000
//lean:ensures true
func EmptyLast(old, new, e, s string) string {
	return strings.NewReplacer(old, new, "", e).Replace(s)
}

// Overlap has old strings that overlap: "a" is first, so "aa" never matches.
//
//lean:requires len(s) < 1000000000000
//lean:ensures true
func Overlap(s string) string {
	return strings.NewReplacer("a", "1", "aa", "2", "e", "a").Replace(s)
}

// Longer has the longer old string first.
//
//lean:requires len(s) < 1000000000000
//lean:ensures true
func Longer(s string) string {
	return strings.NewReplacer("aa", "2", "a", "1", "a", "3").Replace(s)
}

// Bytes has old strings of one byte and new strings of one byte, which Go
// replaces with a table.
//
//lean:requires len(s) < 1000000000000
//lean:ensures true
func Bytes(s string) string {
	return strings.NewReplacer("a", "e", "e", "a", "a", "x", "\xff", "?").Replace(s)
}

// Seeded puts t in the input, so that the old strings t and t+t match: the
// longer one is first, then t, then the empty string.
//
//lean:requires len(s) < 1000000 && len(t) < 1000000
//lean:ensures true
func Seeded(s, t string) string {
	return strings.NewReplacer(t+t, "2", t, "1", "", "|").Replace(s + t + s + t + t)
}

// SeededShort has t first, so t+t never matches.
//
//lean:requires len(s) < 1000000 && len(t) < 1000000
//lean:ensures true
func SeededShort(s, t string) string {
	return strings.NewReplacer(t, "1", t+t, "2", "a", t).Replace(t + s + t + t)
}

// Odd has an odd number of arguments: strings.NewReplacer panics.
//
//lean:may_panic
//lean:ensures true
func Odd(a, b, c, s string) string {
	return strings.NewReplacer(a, b, c).Replace(s)
}
