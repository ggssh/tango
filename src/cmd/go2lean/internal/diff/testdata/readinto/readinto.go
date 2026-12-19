// Package readinto reads into a slice that a caller gives (issue #141). In
// Go the caller sees the bytes that the read wrote, so each Fill function
// must give its slice back, as for a direct write p[i] = v. The readers are
// strings.Reader, bytes.Reader and bytes.Buffer, whose bytes the model
// knows, so TestReadInto can compare Go and Lean.
package readinto

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// FillS reads r into buf: the Fill of the issue.
func FillS(r *strings.Reader, buf []byte) int {
	n, _ := r.Read(buf)
	return n
}

// Caller is the Caller of the issue: it gives the byte that FillS read.
func Caller(s string) byte {
	r := strings.NewReader(s)
	buf := make([]byte, 1)
	FillS(r, buf)
	return buf[0]
}

// sum gives a digest of all the bytes of p, so that a case sees each byte.
func sum(p []byte) int {
	n := len(p)
	for _, b := range p {
		n = n*31 + int(b)
	}
	return n
}

// FillParam reads into its parameter: the differential test prints the
// new buf too.
func FillParam(s string, buf []byte) int {
	r := strings.NewReader(s)
	n, _ := r.Read(buf)
	return n
}

// FillPart reads into a part of buf.
func FillPart(r *strings.Reader, buf []byte) int {
	n, _ := r.Read(buf[1:])
	return n
}

func CallerPart(s string) int {
	r := strings.NewReader(s)
	buf := make([]byte, 3)
	FillPart(r, buf)
	return sum(buf)
}

// FillBytes reads a bytes.Reader, FillBuffer a bytes.Buffer.
func FillBytes(r *bytes.Reader, buf []byte) int {
	n, _ := r.Read(buf)
	return n
}

func CallerBytes(s string) int {
	r := bytes.NewReader([]byte(s))
	buf := make([]byte, 2)
	n := FillBytes(r, buf)
	return n*1000 + sum(buf)
}

func FillBuffer(b *bytes.Buffer, buf []byte) int {
	n, _ := b.Read(buf[:2])
	return n
}

func CallerBuffer(s string) int {
	b := bytes.NewBufferString(s)
	buf := make([]byte, 3)
	FillBuffer(b, buf)
	FillBuffer(b, buf)
	return sum(buf)
}

// Box has a slice behind a pointer.
type Box struct{ buf []byte }

func FillBox(r *strings.Reader, b *Box) int {
	n, _ := r.Read(b.buf)
	return n
}

func CallerBox(s string) int {
	b := &Box{buf: make([]byte, 2)}
	r := strings.NewReader(s)
	FillBox(r, b)
	return sum(b.buf)
}

// Twice calls FillS, which reads into its parameter, through a function.
func Twice(r *strings.Reader, buf []byte) int {
	n := FillS(r, buf)
	m := FillPart(r, buf)
	return n + m
}

func CallerTwice(s string) int {
	r := strings.NewReader(s)
	buf := make([]byte, 2)
	n := Twice(r, buf)
	return n*1000 + sum(buf)
}

// FillLoop reads r into buf at each index, in a loop.
func FillLoop(r *strings.Reader, buf []byte) int {
	total := 0
	//lean:decreases len(buf) - i
	for i := 0; i < len(buf); i++ {
		n, _ := r.Read(buf[i:])
		total += n
	}
	return total
}

func CallerLoop(s string) int {
	r := strings.NewReader(s)
	buf := make([]byte, 3)
	n := FillLoop(r, buf)
	return n*1000 + sum(buf)
}

// Encode writes the bytes of c into p, as utf8.EncodeRune does.
func Encode(p []byte, c rune) int {
	return utf8.EncodeRune(p, c)
}

func CallerEncode(c rune) int {
	p := make([]byte, 4)
	n := Encode(p, c)
	return n*1000 + sum(p)
}
