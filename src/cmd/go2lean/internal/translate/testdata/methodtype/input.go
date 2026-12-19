// Package methodtype has methods, fields and functions with the name of
// another declaration of the package (#102). In `def T.m`, Lean opens the
// namespace T, so a name that is also a member of T must be the full name.
package methodtype

import "errors"

// A method with the name of a type: its Lean name has a prime.

type List struct {
	items []int
}

type Iter struct {
	list *List
	i    int
}

func (l *List) Iter() Iter {
	return Iter{list: l, i: 0}
}

func (l *List) Len() int {
	return len(l.items)
}

func (it Iter) Done() bool {
	return it.i >= it.list.Len()
}

func (it *Iter) Advance() {
	it.i++
}

func Second(l *List) int {
	it := l.Iter()
	it.Advance()
	if it.Done() {
		return -1
	}
	return it.list.items[it.i]
}

// A field with the name of a type, and a package variable with the name
// of a field.

type Pos struct {
	X int
}

type Node struct {
	Pos   Pos
	limit int
}

var limit = 4

var ErrFar = errors.New("far")

func (n Node) Shift() Node {
	p := Pos{X: n.Pos.X + 1}
	return Node{Pos: p, limit: n.limit}
}

func (n Node) Check() error {
	if n.Pos.X > limit || n.Pos.X > n.limit {
		return ErrFar
	}
	return nil
}

// A field with the name of a package variable that is an error.

type Result struct {
	ErrFar error
}

func (r Result) Get() error {
	if r.ErrFar != nil {
		return ErrFar
	}
	return nil
}

// A function with the name of a method.

func Done(n int) bool {
	return n > 3
}

func (n Node) Done() bool {
	return Done(n.Pos.X)
}

// An interface whose method has the name of a type, and whose method takes
// a struct that is a case of the interface.

type Area struct {
	v int
}

type Shape interface {
	Area() Area
	Grow(o Sq) int
}

type Sq struct {
	side int
}

func (s Sq) Area() Area {
	return Area{v: s.side * s.side}
}

func (s Sq) Grow(o Sq) int {
	return s.side + o.side
}

func Total(s Shape) int {
	return s.Area().v + s.Grow(Sq{side: 1})
}

func Use() int {
	return Total(Sq{side: 2})
}

// mk has the name of the constructor that Lean makes for a structure: in a
// method of Sq it is Sq.mk, so the call has the full name.
func mk(n int) int {
	return n + 1
}

func (s Sq) Next() int {
	return mk(s.side)
}
