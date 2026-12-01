package aoc2026

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

func countIDs(r io.Reader) ([1000]int, error) {
	s := scanner.NewScanner(r, convert.ScanNumber[int])
	var counts [1000]int
	for id := range s.Values() {
		if id < 0 || id >= len(counts) {
			return [1000]int{}, fmt.Errorf("ID %d outside 0..%d", id, len(counts)-1)
		}
		counts[id]++
	}
	if err := s.Err(); err != nil {
		return [1000]int{}, fmt.Errorf("read IDs: %w", err)
	}
	return counts, nil
}

func mostCommon(a, b int) int {
	return cmp.Compare(b, a)
}

func leastCommon(a, b int) int {
	return cmp.Compare(a, b)
}

func day01(r io.Reader, rank func(a, b int) int) (string, error) {
	const k = 3
	counts, err := countIDs(r)
	if err != nil {
		return "", err
	}
	var ids []int
	for id, count := range counts {
		if count > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) < k {
		return "", fmt.Errorf("need %d distinct IDs, got %d", k, len(ids))
	}
	slices.SortStableFunc(ids, func(a, b int) int {
		return rank(counts[a], counts[b])
	})
	if len(ids) > k && counts[ids[k-1]] == counts[ids[k]] {
		return "", fmt.Errorf("IDs %d and %d tie for rank %d with %d occurrences", ids[k-1], ids[k], k, counts[ids[k]])
	}
	product := 1
	for _, id := range ids[:k] {
		product *= id
	}
	return strconv.Itoa(product), nil
}

func day01p01(r io.Reader) (string, error) {
	return day01(r, mostCommon)
}

func day01p02(r io.Reader) (string, error) {
	return day01(r, leastCommon)
}
