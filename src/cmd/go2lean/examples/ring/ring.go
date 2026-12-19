// Package ring is a ring buffer of a fixed capacity, for go2lean issue #5.
package ring

// Ring is a FIFO queue. The elements are buf[start], buf[start+1], … (modulo
// len(buf)); there are n of them.
type Ring struct {
	buf   []int
	start int
	n     int
}

// New makes an empty ring with room for capacity elements.
//
//lean:requires capacity > 0
//lean:ensures  result != nil && len(result.buf) == capacity && result.start == 0 && result.n == 0
func New(capacity int) *Ring {
	return &Ring{buf: make([]int, capacity)}
}

// Push adds x at the end. It returns false if the ring is full.
//
// The index is start + n modulo len(buf). The code does not compute
// start + n, because that can overflow when len(buf) > 2^62; the proof finds
// that.
//
//lean:requires r != nil && 0 <= r.start && r.start < len(r.buf) && 0 <= r.n && r.n <= len(r.buf)
//lean:ensures  r != nil && len(r.buf) == len(old(r).buf) && r.start == old(r).start
//lean:ensures  0 <= r.n && r.n <= len(r.buf)
//lean:ensures  result == (old(r).n < len(old(r).buf))
//lean:ensures  result ==> r.n == old(r).n + 1 && r.buf[(r.start+old(r).n)%len(r.buf)] == x
//lean:ensures  !result ==> r.n == old(r).n
func (r *Ring) Push(x int) bool {
	if r.n == len(r.buf) {
		return false
	}
	i := r.start - (len(r.buf) - r.n) // start + n - len, in (-len, len)
	if i < 0 {
		i += len(r.buf)
	}
	r.buf[i] = x
	r.n++
	return true
}

// Pop removes the first element and returns it. It returns false if the
// ring is empty.
//
//lean:requires r != nil && 0 <= r.start && r.start < len(r.buf) && 0 <= r.n && r.n <= len(r.buf)
//lean:ensures  r != nil && len(r.buf) == len(old(r).buf)
//lean:ensures  0 <= r.start && r.start < len(r.buf) && 0 <= r.n && r.n <= len(r.buf)
//lean:ensures  ok == (old(r).n > 0)
//lean:ensures  ok ==> x == old(r).buf[old(r).start] && r.n == old(r).n - 1 && r.start == (old(r).start+1)%len(r.buf)
//lean:ensures  !ok ==> x == 0 && r.n == 0
func (r *Ring) Pop() (x int, ok bool) {
	if r.n == 0 {
		return 0, false
	}
	x = r.buf[r.start]
	r.start = (r.start + 1) % len(r.buf)
	r.n--
	return x, true
}

// Len is the number of elements.
//
//lean:requires r != nil
//lean:ensures  result == r.n
func (r *Ring) Len() int {
	return r.n
}
