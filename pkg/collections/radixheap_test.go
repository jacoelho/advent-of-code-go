package collections

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestRadixHeapPopsLowestPriorityAcrossInterleavedOperations(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for trial := range 500 {
		var h RadixHeap[int]
		base := []int{0, math.MaxInt - 1<<20}[trial%2]
		last := base
		var reference []int
		for range random.IntN(64) {
			if len(reference) > 0 && random.IntN(3) == 0 {
				slices.Sort(reference)
				want := reference[0]
				reference = reference[1:]
				elem, priority, ok := h.Pop()
				if !ok || priority != want || elem != want {
					t.Fatalf("trial %d: Pop = %d, %d, %v; want %d", trial, elem, priority, ok, want)
				}
				last = want
				continue
			}
			priority := last + random.IntN(1<<random.IntN(20))
			h.Push(priority, priority)
			reference = append(reference, priority)
		}
		if h.Len() != len(reference) {
			t.Fatalf("trial %d: Len = %d; want %d", trial, h.Len(), len(reference))
		}
		slices.Sort(reference)
		for _, want := range reference {
			if elem, priority, ok := h.Pop(); !ok || priority != want || elem != want {
				t.Fatalf("trial %d: drain Pop = %d, %d, %v; want %d", trial, elem, priority, ok, want)
			}
		}
		if _, _, ok := h.Pop(); ok {
			t.Fatalf("trial %d: Pop on drained heap succeeded", trial)
		}
	}
}

func TestRadixHeapAcceptsMaxIntPriority(t *testing.T) {
	var h RadixHeap[string]
	h.Push(math.MaxInt, "max")
	h.Push(0, "zero")
	for _, want := range []int{0, math.MaxInt} {
		if _, priority, ok := h.Pop(); !ok || priority != want {
			t.Fatalf("Pop priority = %d, %v; want %d", priority, ok, want)
		}
	}
}

func TestRadixHeapRejectsPriorityBelowLastPopped(t *testing.T) {
	for _, test := range []struct {
		name   string
		pushed []int
		pops   int
		low    int
	}{
		{"negative on empty heap", nil, 0, -1},
		{"below last popped", []int{3, 5}, 1, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			var h RadixHeap[int]
			for _, p := range test.pushed {
				h.Push(p, p)
			}
			for range test.pops {
				h.Pop()
			}
			defer func() {
				if recover() == nil {
					t.Fatalf("Push(%d) did not panic", test.low)
				}
			}()
			h.Push(test.low, test.low)
		})
	}
}

func TestRadixHeapPopReleasesReferences(t *testing.T) {
	var h RadixHeap[*int]
	values := []*int{new(3), new(1), new(2)}
	for _, v := range values {
		h.Push(*v, v)
	}
	for range values {
		got, _, _ := h.Pop()
		for _, bucket := range h.buckets {
			for _, held := range bucket[:cap(bucket)] {
				if held.elem == got {
					t.Fatalf("heap still retains popped value %d", *got)
				}
			}
		}
	}
}
