// Package lib has methods of one name on several types. Only A.Fill writes
// its argument.
package lib

type A struct{}

func (A) Fill(b []int) { b[0] = 1 }

type B struct{}

func (B) Fill(b []int) {}

type C struct{}

func (C) Fill(b []int) {}

type D struct{}

func (D) Fill(b []int) {}

type E struct{}

func (E) Fill(b []int) {}

type F struct{}

func (F) Fill(b []int) {}

type G struct{}

func (G) Fill(b []int) {}

func Fill(b []int) {}
