// Package inputreject reads inputs where the model cannot (issue #138): an
// input runs in GoIO, and a function literal, an init function, a
// package-level variable, a function value, a call through an interface and
// the Error method of an error type are GoM terms.
package inputreject

import (
	"os"
	"time"
)

// Start is read once, when the package starts.
var Start = time.Now()

var table []int64

func init() {
	table = append(table, time.Now().Unix())
}

func now() time.Time { return time.Now() }

// Later calls time.Now in a function literal.
//
//lean:ensures true
func Later() int64 {
	f := func() int64 { return time.Now().Unix() }
	return f()
}

// Value uses a function that reads the clock as a value.
//
//lean:ensures true
func Value() int64 {
	g := now
	return g().Unix()
}

type Clock struct{ off int64 }

func (c Clock) Now() int64 { return time.Now().Unix() + c.off }

type Source interface{ Now() int64 }

// Through calls the method through the interface.
//
//lean:ensures true
func Through(s Source) int64 {
	return s.Now()
}

// Method uses a method that reads the clock as a value.
//
//lean:ensures true
func Method(c Clock) int64 {
	m := c.Now
	return m()
}

type FileErr struct{ name string }

func (e FileErr) Error() string {
	if _, err := os.Stat(e.name); err != nil {
		return "missing"
	}
	return "present"
}

// Check gives a FileErr.
//
//lean:ensures true
func Check(name string) error {
	return FileErr{name: name}
}

// Uses reads the variable and the table.
//
//lean:ensures true
func Uses() int64 {
	return Start.Unix() + int64(len(table))
}
