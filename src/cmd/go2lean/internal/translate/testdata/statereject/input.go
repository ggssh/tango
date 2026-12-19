package statereject

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func Copy(b strings.Builder) strings.Builder {
	c := b
	return c
}

func Pass(w io.Writer) {
	var b bytes.Buffer
	use(&b)
	_ = w
}

func use(w io.Writer) {}

func Expr(b *strings.Builder) error {
	return b.WriteByte('x')
}

func Share(b *bytes.Buffer) []byte {
	return b.Bytes()
}

func After() int {
	var b bytes.Buffer
	b.WriteString("a")
	p := b.Bytes()
	b.Reset()
	b.WriteString("b")
	return len(p)
}

func Truncate(b *bytes.Buffer) {
	b.Truncate(1)
}

func Copy2(b *bytes.Buffer) {
	var c strings.Builder
	fmt.Fprintf(&c, "%d", 1)
	io.Copy(&c, nil)
}
