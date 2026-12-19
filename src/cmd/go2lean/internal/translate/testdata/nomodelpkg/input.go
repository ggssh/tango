// Package nomodelpkg uses standard library packages that have no model in
// go2lean: encoding/csv, container/list and text/tabwriter. A newer go2lean
// can add their models, so each error gives the upgrade, the issue and the
// workaround until then (//lean:trusted).
package nomodelpkg

import (
	"container/list"
	"encoding/csv"
	"io"
	"strings"
	"text/tabwriter"
)

// Rows calls functions and a method of a package with no model, and has a
// variable of a type of it.
func Rows(s string) int {
	r := csv.NewReader(strings.NewReader(s))
	rows, err := r.ReadAll()
	if err != nil {
		return 0
	}
	return len(rows)
}

// Len has a parameter of a type of a package with no model.
func Len(l *list.List) int { return l.Len() }

// Flush has a parameter of a type of a package with no model.
func Flush(w *tabwriter.Writer) error { return w.Flush() }

// Discard reads a variable of the standard library with no model.
func Discard() int {
	w := io.Discard
	_ = w
	return 0
}

// Queue has a field of a type of a package with no model.
type Queue struct {
	items list.List
	n     int
}

// Embedded has an embedded field of a type of a package with no model.
type Embedded struct {
	list.List
}
