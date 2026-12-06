package collections

import "golang.org/x/exp/constraints"

// BitSet is a set of small non-negative integers stored one bit per value.
// A BitSet from NewBitSet(n) holds values in [0, n). A value outside that
// range panics, except that values from n up to the next multiple of 64 are
// accepted silently.
type BitSet[T constraints.Integer] []uint64

// NewBitSet returns an empty set that holds values in [0, n).
func NewBitSet[T constraints.Integer](n int) BitSet[T] {
	return make(BitSet[T], (n+63)/64)
}

// Add inserts e into b.
func (b BitSet[T]) Add(e T) {
	b[uint(e)/64] |= 1 << (uint(e) % 64)
}

// Remove deletes e from b if present.
func (b BitSet[T]) Remove(e T) {
	b[uint(e)/64] &^= 1 << (uint(e) % 64)
}

// Contains reports whether e is in b.
func (b BitSet[T]) Contains(e T) bool {
	return b[uint(e)/64]&(1<<(uint(e)%64)) != 0
}
