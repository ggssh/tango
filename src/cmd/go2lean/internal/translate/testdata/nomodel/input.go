package nomodel

import (
	"bytes"
	"slices"
	"strings"
	"unicode"
)

func Cut(a, b []byte) bool { _, _, ok := bytes.Cut(a, b); return ok }

func Title(s string) string { return strings.Title(s) }

func Punct(r rune) bool { return unicode.IsPunct(r) }

func Apply(f func(int) int, x int) int { return f(x) }

func Max(a []int) int { return slices.MaxFunc(a, func(x, y int) int { return x - y }) }

func Write(b *strings.Builder) int { return b.Cap() }
