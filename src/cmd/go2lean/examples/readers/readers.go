// Package readers has the read methods of bytes.Buffer, strings.Reader and
// bytes.Reader, and io.ReadAll and io.Copy on them, for go2lean issue #60. A
// buffer holds its unread bytes, so each read removes bytes from the front.
package readers

import (
	"bytes"
	"io"
	"strings"
)

// Total reads all of r and gives the number of bytes. The model does not know what an
// io.Reader gives, so the proof shows only that the function does not panic.
//
//lean:ensures true
func Total(r io.Reader) (int, error) {
	data, err := io.ReadAll(r)
	return len(data), err
}

// ReadAllString gives the text that a new reader of s gives: the same text.
//
//lean:ensures result1 == nil ==> len(result0) == len(s)
func ReadAllString(s string) (string, error) {
	data, err := io.ReadAll(strings.NewReader(s))
	return string(data), err
}

// Drain reads b to its end and gives the number of bytes that it read. The buffer is
// empty after the call.
//
//lean:requires b != nil && b.Len() < 1000
//lean:ensures result >= 0 && result < 1000
func Drain(b *bytes.Buffer) int {
	n := 0
	//lean:invariant b != nil && n >= 0 && n + b.Len() < 1000
	//lean:decreases b.Len()
	for b.Len() > 0 {
		_, err := b.ReadByte()
		if err != nil {
			break
		}
		n++
	}
	return n
}

// Pop removes the first byte of b, and says if there was one.
//
//lean:requires b != nil
//lean:ensures !result1 ==> b.Len() == 0
func Pop(b *bytes.Buffer) (byte, bool) {
	c, err := b.ReadByte()
	if err != nil {
		return 0, false
	}
	return c, true
}

// FirstLine gives the text of s up to the first newline, and the text after it. If s has no
// newline, the first is all of s.
//
//lean:ensures len(result0) + len(result1) <= len(s)
func FirstLine(s string) (string, string) {
	b := bytes.NewBufferString(s)
	line, err := b.ReadString('\n')
	if err != nil {
		return line, ""
	}
	return line[:len(line)-1], b.String()
}

// Take gives the first n bytes of s, or all of s if it is shorter, and the rest.
//
//lean:requires n >= 0
//lean:ensures len(result0) <= n && len(result0) + len(result1) == len(s)
func Take(s string, n int) (string, string) {
	b := bytes.NewBufferString(s)
	head := b.Next(n)
	return string(head), b.String()
}

// Cut keeps the first n unread bytes of b. It panics if n is not in the range of b.
//
//lean:requires b != nil && n >= 0 && n <= b.Len()
//lean:ensures b.Len() == n
func Cut(b *bytes.Buffer, n int) {
	b.Truncate(n)
}

// FirstRune gives the first rune of s, and its size in bytes; the size is 0 if s is empty.
//
//lean:ensures result1 >= 0 && result1 <= 4
func FirstRune(s string) (rune, int) {
	r := strings.NewReader(s)
	c, size, err := r.ReadRune()
	if err != nil {
		return 0, 0
	}
	return c, size
}

// CountRunes gives the number of runes of s, read with a strings.Reader.
//
//lean:requires len(s) < 1000
//lean:ensures result >= 0 && result <= len(s)
func CountRunes(s string) int {
	r := strings.NewReader(s)
	n := 0
	//lean:invariant r != nil && n >= 0 && n + r.Len() <= len(s)
	//lean:decreases r.Len()
	for r.Len() > 0 {
		_, _, err := r.ReadRune()
		if err != nil {
			break
		}
		n++
	}
	return n
}

// Fill reads from r into p, and gives the number of bytes that it read. The bytes of p
// after that number do not change.
//
//lean:requires r != nil
//lean:ensures result >= 0 && result <= len(p)
func Fill(r *strings.Reader, p []byte) int {
	n, _ := r.Read(p)
	return n
}

// Remaining gives the number of unread bytes of r, and the size of the whole text.
//
//lean:requires r != nil
//lean:ensures result0 >= 0
func Remaining(r *strings.Reader) (int, int) {
	return r.Len(), int(r.Size())
}

// Owned gives the number of bytes of a buffer that has the bytes of s.
//
//lean:ensures result == len(s)
func Owned(s string) int {
	b := bytes.NewBuffer([]byte(s))
	return b.Len()
}

// Slurp reads the rest of b, and gives the bytes.
//
//lean:requires b != nil
//lean:ensures true
func Slurp(b *bytes.Buffer) ([]byte, error) {
	return io.ReadAll(b)
}

// Send writes the unread bytes of b to w, and empties b.
//
//lean:requires b != nil
//lean:ensures true
func Send(w io.Writer, b *bytes.Buffer) (int64, error) {
	return io.Copy(w, b)
}

// SendTo is Send with the method of the buffer.
//
//lean:requires b != nil
//lean:ensures true
func SendTo(w io.Writer, b *bytes.Buffer) (int64, error) {
	return b.WriteTo(w)
}
