package syncreject

import (
	"sync"
	"sync/atomic"
)

type ID string

func Pointer(c *atomic.Int64) int64 {
	return c.Add(1)
}

func Variable(p *int64) int64 {
	return atomic.AddInt64(p, 1)
}

func Key(m *sync.Map, k any) {
	var n sync.Map
	n.Store(k, 1)
}

func Named(id ID) {
	var m sync.Map
	m.Store(id, 1)
}

func Float(f float64) {
	var m sync.Map
	m.Store(f, 1)
}

func Each() {
	var m sync.Map
	m.Range(func(k, v any) bool { return true })
}

func Val() any {
	var v atomic.Value
	return v.Load()
}

type Holder struct {
	m sync.Map
}

func (h *Holder) Put(k string) {
	h.m.Store(k, 1)
}
