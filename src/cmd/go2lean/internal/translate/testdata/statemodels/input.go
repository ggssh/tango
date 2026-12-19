package statemodels

import (
	"bytes"
	"fmt"
	"strings"
)

type Out struct {
	buf bytes.Buffer
	n   int
}

func Build(xs []string) string {
	var b strings.Builder
	for i, x := range xs {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(x)
	}
	b.WriteRune('é')
	return b.String()
}

func Pointer(b *bytes.Buffer, p []byte) int {
	b.Write(p)
	fmt.Fprintf(b, "%d", len(p))
	return b.Len()
}

func Local() []byte {
	b := &bytes.Buffer{}
	n, err := b.WriteString("ab")
	if err != nil || n != 2 {
		return nil
	}
	return b.Bytes()
}

func (o *Out) Put(s string) {
	o.buf.WriteString(s)
	o.n++
}

func Print(x int) string {
	var b strings.Builder
	fmt.Fprint(&b, x)
	fmt.Fprintln(&b, x, "a")
	b.Reset()
	b.Grow(4)
	return b.String()
}

func New(s string) int {
	b := bytes.NewBufferString(s)
	return b.Len()
}
