package collections

import (
	"fmt"
	"math/bits"
)

type radixItem[E any] struct {
	priority int
	elem     E
}

// A RadixHeap is a min-queue over nonnegative int priorities that never pops
// below its last popped priority, as in Dijkstra and A* searches. Push and Pop
// take amortised O(log P) time, where P is the largest priority. The zero value
// is an empty heap. Order among equal priorities is unspecified.
type RadixHeap[E any] struct {
	buckets [bits.UintSize][]radixItem[E]
	last    int
	size    int
}

// Push adds elem with priority. It panics if priority is below the last
// popped priority, or below zero before any pop.
func (h *RadixHeap[E]) Push(priority int, elem E) {
	if priority < h.last {
		panic(fmt.Sprintf("collections: RadixHeap priority %d is below last popped %d", priority, h.last))
	}
	h.put(radixItem[E]{priority, elem})
	h.size++
}

func (h *RadixHeap[E]) put(item radixItem[E]) {
	i := bits.Len(uint(item.priority ^ h.last))
	h.buckets[i] = append(h.buckets[i], item)
}

// Pop removes and returns an element with the lowest priority and that
// priority, or (zero, 0, false) when empty.
func (h *RadixHeap[E]) Pop() (E, int, bool) {
	var zero radixItem[E]
	if h.size == 0 {
		return zero.elem, 0, false
	}
	if len(h.buckets[0]) == 0 {
		i := 1
		for len(h.buckets[i]) == 0 {
			i++
		}
		bucket := h.buckets[i]
		h.last = bucket[0].priority
		for _, item := range bucket[1:] {
			h.last = min(h.last, item.priority)
		}
		for _, item := range bucket {
			h.put(item)
		}
		clear(bucket)
		h.buckets[i] = bucket[:0]
	}
	bucket := h.buckets[0]
	item := bucket[len(bucket)-1]
	bucket[len(bucket)-1] = zero
	h.buckets[0] = bucket[:len(bucket)-1]
	h.size--
	return item.elem, item.priority, true
}

// Len returns the number of elements in the heap.
func (h *RadixHeap[E]) Len() int {
	return h.size
}
