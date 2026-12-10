package aoc2015

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"math/bits"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

func readPackageWeights(r io.Reader, groups int) ([]int, int, error) {
	s := scanner.NewScanner(r, convert.ScanNumber[int])
	weights := slices.Collect(s.Values())
	if err := s.Err(); err != nil {
		return nil, 0, err
	}
	if len(weights) < groups || len(weights) > 64 {
		return nil, 0, fmt.Errorf("need %d to 64 packages", groups)
	}
	total := 0
	for _, weight := range weights {
		sum, ok := xmath.CheckedAdd(total, weight)
		if weight <= 0 || !ok {
			return nil, 0, fmt.Errorf("invalid package weight %d", weight)
		}
		total = sum
	}
	if total%groups != 0 {
		return nil, 0, fmt.Errorf("total weight is not divisible by %d", groups)
	}
	target := total / groups
	slices.SortFunc(weights, func(a, b int) int { return cmp.Compare(b, a) })
	if weights[0] > target {
		return nil, 0, fmt.Errorf("package exceeds group weight")
	}
	return weights, target, nil
}

type packagePartitioner struct {
	weights []int
	target  int
	failed  map[uint64]bool
}

func (p packagePartitioner) partition(remaining uint64, count int) bool {
	if count == 1 {
		return true
	}
	if p.failed[remaining] {
		return false
	}
	first := bits.TrailingZeros64(remaining)
	// Groups are interchangeable; fix one package to avoid enumerating their permutations.
	if p.fill(remaining, count, first+1, p.target-p.weights[first], 1<<first) {
		return true
	}
	p.failed[remaining] = true
	return false
}

func (p packagePartitioner) fill(remaining uint64, count, start, needed int, chosen uint64) bool {
	if needed == 0 {
		return p.partition(remaining&^chosen, count-1)
	}
	for i := start; i < len(p.weights); i++ {
		if remaining&(1<<i) == 0 || p.weights[i] > needed {
			continue
		}
		if p.fill(remaining, count, i+1, needed-p.weights[i], chosen|1<<i) {
			return true
		}
	}
	return false
}

func saturatingProduct(product, weight int) int {
	if next, ok := xmath.CheckedMul(product, weight); ok {
		return next
	}
	return math.MaxInt
}

type firstGroupSearch struct {
	packagePartitioner
	groups int
	best   int
	found  bool
}

func (search *firstGroupSearch) choose(start, count, needed int, chosen uint64, product int) {
	weights := search.weights
	if count == 0 {
		all := uint64(1)<<len(weights) - 1
		if needed == 0 && (!search.found || product < search.best) && search.partition(all&^chosen, search.groups-1) {
			search.best, search.found = product, true
		}
		return
	}
	if needed <= 0 || len(weights)-start < count {
		return
	}
	for i := start; i <= len(weights)-count; i++ {
		if weights[i] > needed {
			continue
		}
		next := saturatingProduct(product, weights[i])
		if search.found && next >= search.best {
			continue
		}
		search.choose(i+1, count-1, needed-weights[i], chosen|1<<i, next)
	}
}

func balancePackages(r io.Reader, groups int) (string, error) {
	weights, target, err := readPackageWeights(r, groups)
	if err != nil {
		return "", err
	}
	partitioner := packagePartitioner{weights: weights, target: target, failed: make(map[uint64]bool)}
	for size := 1; size <= len(weights)/groups; size++ {
		search := firstGroupSearch{packagePartitioner: partitioner, groups: groups, best: math.MaxInt}
		search.choose(0, size, target, 0, 1)
		if !search.found {
			continue
		}
		if search.best == math.MaxInt {
			return "", fmt.Errorf("quantum entanglement overflows int64")
		}
		return strconv.Itoa(search.best), nil
	}
	return "", fmt.Errorf("packages cannot form %d equal groups", groups)
}

func day24p01(r io.Reader) (string, error) {
	return balancePackages(r, 3)
}

func day24p02(r io.Reader) (string, error) {
	return balancePackages(r, 4)
}
