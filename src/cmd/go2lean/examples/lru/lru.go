// Package lru is a least-recently-used cache, for go2lean issue #6.
//
// It does not use container/list: a doubly linked list has two pointers to
// each node, which the ownership rules of go2lean do not permit. Each entry
// has the time of its last use, and Put removes the entry with the oldest
// time when the cache is full.
package lru

type entry[K comparable, V comparable] struct {
	key   K
	val   V
	stamp int // the time of the last use
}

// Cache keeps at most cap entries. V is comparable only because the
// contracts compare values with ==, and contracts follow the Go type rules.
type Cache[K comparable, V comparable] struct {
	cap     int
	entries []entry[K, V]
	clock   int
}

// New makes an empty cache.
//
//lean:requires capacity > 0
//lean:ensures  result != nil && result.cap == capacity && len(result.entries) == 0 && result.clock == 0
func New[K comparable, V comparable](capacity int) *Cache[K, V] {
	return &Cache[K, V]{cap: capacity}
}

// find gives the index of an entry for k, or -1.
//
//lean:ensures result >= -1 && result < len(entries)
//lean:ensures result >= 0 ==> entries[result].key == k
//lean:ensures result == -1 ==> (forall j int :: 0 <= j && j < len(entries) ==> entries[j].key != k)
func find[K comparable, V comparable](entries []entry[K, V], k K) int {
	r := -1
	//lean:invariant r >= -1 && r < i
	//lean:invariant r >= 0 ==> entries[r].key == k
	//lean:invariant r == -1 ==> (forall j int :: 0 <= j && j < i ==> entries[j].key != k)
	for i := range entries {
		if r == -1 && entries[i].key == k {
			r = i
		}
	}
	return r
}

// Get gives the value for k, and makes it the most recently used entry.
//
//lean:requires c != nil && 0 <= c.clock && c.clock < 1<<62
//lean:ensures  c != nil && len(c.entries) == len(old(c).entries) && c.cap == old(c).cap
//lean:ensures  ok ==> (exists i int :: 0 <= i && i < len(c.entries) && c.entries[i].key == k && c.entries[i].val == v)
func (c *Cache[K, V]) Get(k K) (v V, ok bool) {
	i := find(c.entries, k)
	if i < 0 {
		return v, false
	}
	c.clock++
	c.entries[i].stamp = c.clock
	return c.entries[i].val, true
}

// Put sets the value for k. If the cache is full and has no entry for k,
// it removes the least recently used entry.
//
//lean:requires c != nil && c.cap > 0 && len(c.entries) <= c.cap && 0 <= c.clock && c.clock < 1<<62
//lean:ensures  c != nil && c.cap == old(c).cap && len(c.entries) <= c.cap
//lean:ensures  exists i int :: 0 <= i && i < len(c.entries) && c.entries[i].key == k && c.entries[i].val == v
func (c *Cache[K, V]) Put(k K, v V) {
	c.clock++
	if i := find(c.entries, k); i >= 0 {
		c.entries[i].val = v
		c.entries[i].stamp = c.clock
		return
	}
	if len(c.entries) < c.cap {
		c.entries = append(c.entries, entry[K, V]{key: k, val: v, stamp: c.clock})
		return
	}
	old := 0
	//lean:invariant 0 <= old && old < len(c.entries)
	for i := range c.entries {
		if c.entries[i].stamp < c.entries[old].stamp {
			old = i
		}
	}
	c.entries[old] = entry[K, V]{key: k, val: v, stamp: c.clock}
}

// Len is the number of entries.
//
//lean:requires c != nil
//lean:ensures  result == len(c.entries)
func (c *Cache[K, V]) Len() int {
	return len(c.entries)
}
