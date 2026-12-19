package bytesalias

import "bytes"

type T struct{ B []byte }

// In Go the results of bytes.TrimSpace, bytes.Split and a[i:j] share memory
// with the argument. The model gives copies, so each of these is rejected.

func Return(p []byte) []byte { return bytes.TrimSpace(p) }

func ReturnVar(p []byte) []byte {
	r := bytes.TrimPrefix(p, []byte("x"))
	return r
}

func ReturnPart(p []byte) []byte {
	parts := bytes.Split(p, []byte(","))
	return parts[0]
}

func ReturnRange(p []byte) []byte {
	fs := bytes.Fields(p)
	for _, f := range fs {
		return f
	}
	return []byte{}
}

func ReturnSub(p []byte) []byte {
	r := p[1:]
	return r
}

func InStruct(p []byte) T { return T{B: bytes.TrimSpace(p)} }

func InField(p []byte) T {
	var t T
	t.B = bytes.TrimSuffix(p, []byte("x"))
	return t
}

func Write(p []byte) int {
	q := bytes.TrimSpace(p)
	p[0] = 1
	return len(q)
}
