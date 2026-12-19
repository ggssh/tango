package sysreject

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Sink struct{ n int }

func (s *Sink) Write(p []byte) (int, error) { return len(p), nil }

type Locked struct {
	sync.Mutex
	n int
}

func Count(w io.Writer) int {
	n, err := fmt.Fprintf(w, "x")
	if err != nil {
		return 0
	}
	return n
}

func Custom() {
	s := &Sink{}
	fmt.Fprintln(s, "x")
}

func Nil(w io.Writer) bool { return w == nil }

func NilFile() bool { return os.Stdout == nil }

func Zero() {
	var w io.Writer
	fmt.Fprintln(w, "x")
}

func Embedded(l *Locked) {
	l.Lock()
	l.Unlock()
}

func Try(m *sync.Mutex) bool { return m.TryLock() }

func Elapsed(t time.Time) string { return t.String() }

func Later() {
	n := fmt.Sprintln("x")
	fmt.Print(n)
}
