package osreject

import (
	"flag"
	"log"
	"os"
	"sync"
)

type Service struct {
	logger *log.Logger
	n      int
}

func Order() string {
	os.Setenv("A", "b")
	return os.Getenv("A")
}

func OrderLookup() bool {
	os.Unsetenv("A")
	_, ok := os.LookupEnv("A")
	return ok
}

func Mode(name string, perm os.FileMode) error {
	return os.WriteFile(name, nil, perm)
}

func Flags(p *string) {
	flag.StringVar(p, "x", "", "usage")
}

func Pointer(o *sync.Once) {
	o.Do(func() {})
}

func Nil(l *log.Logger) bool { return l == nil }

func Window(f *os.File, b []byte) int {
	n, _ := f.Read(b[1:])
	return n
}

func Rename(a, b string) error { return os.Rename(a, b) }

func Exists(name string) bool {
	_, err := os.Stat(name)
	return !os.IsNotExist(err)
}

func Close(f *os.File) {
	f.Close()
	f.Fd()
}
