package syncmodels

import (
	"sync"
	"sync/atomic"
)

type Stats struct {
	hits atomic.Int64
	on   atomic.Bool
}

func (s *Stats) Hit() int64 {
	s.on.Store(true)
	return s.hits.Add(1)
}

func Bump(x uint32) uint32 {
	atomic.AddUint32(&x, 1)
	return atomic.LoadUint32(&x)
}

func Cache(k string) int {
	var m sync.Map
	m.Store(k, 1)
	if v, ok := m.Load(k); ok {
		return v.(int)
	}
	return 0
}
