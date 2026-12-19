package bytesread

import "bytes"

// A read-only use of a subslice result is permitted, and so is the same
// slice two times in a call of a model that writes no argument.

func Words(p []byte) int {
	n := 0
	fs := bytes.Fields(bytes.TrimSpace(p))
	for _, f := range fs {
		if bytes.HasPrefix(f, []byte("#")) {
			break
		}
		n++
	}
	return n
}

func Self(p []byte) bool { return bytes.Equal(p, p) }

func Copy(p []byte) string { return string(bytes.TrimSpace(p)) }
