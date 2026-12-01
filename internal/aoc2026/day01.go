package aoc2026

import (
	"cmp"
	"fmt"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/xiter"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

type idCount struct {
	id    int64
	count int
}

func countIDs(r io.Reader) (map[int64]int, error) {
	s := scanner.NewScanner(r, convert.ScanNumber[int64])
	counts := xiter.Frequencies(s.Values())
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read IDs: %w", err)
	}
	return counts, nil
}

func mostCommon(a, b int) int {
	return cmp.Compare(a, b)
}

func leastCommon(a, b int) int {
	return cmp.Compare(b, a)
}

func day01(r io.Reader, rank func(a, b int) int) (string, error) {
	const k = 3
	counts, err := countIDs(r)
	if err != nil {
		return "", err
	}
	if len(counts) < k {
		return "", fmt.Errorf("need %d distinct IDs, got %d", k, len(counts))
	}
	h := collections.NewHeap(func(a, b idCount) bool {
		return cmp.Or(rank(a.count, b.count), cmp.Compare(a.id, b.id)) < 0
	})
	for id, count := range counts {
		h.Push(idCount{id, count})
		if h.Len() > k+1 {
			h.Pop()
		}
	}
	if h.Len() > k {
		outside, _ := h.Pop()
		if last, _ := h.Peek(); last.count == outside.count {
			return "", fmt.Errorf("IDs %d and %d tie for rank %d with %d occurrences", last.id, outside.id, k, last.count)
		}
	}
	product := int64(1)
	for c := range h.PopSeq() {
		next, ok := xmath.CheckedMul(product, c.id)
		if !ok {
			return "", fmt.Errorf("product of the %d selected IDs overflows int64", k)
		}
		product = next
	}
	return strconv.FormatInt(product, 10), nil
}

func day01p01(r io.Reader) (string, error) {
	return day01(r, mostCommon)
}

func day01p02(r io.Reader) (string, error) {
	return day01(r, leastCommon)
}
