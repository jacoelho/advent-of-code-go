package aoc2026

import (
	"bytes"
	"cmp"
	"io"
	"math"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

type accSegment struct {
	low, high, count int
}

type accOperation struct {
	reflect bool
	value   int
}

func (op accOperation) move(segments []accSegment) []accSegment {
	moved := make([]accSegment, len(segments))
	for i, s := range segments {
		if op.reflect {
			moved[len(segments)-1-i] = accSegment{op.value - s.high, op.value - s.low, s.count}
		} else {
			moved[i] = accSegment{s.low + op.value, s.high + op.value, s.count}
		}
	}
	return moved
}

type accCondition struct {
	comparison byte
	threshold  int
}

func (c accCondition) split(segments []accSegment) (taken, skipped []accSegment) {
	switch c.comparison {
	case '<':
		return cutSegments(segments, c.threshold)
	case '>':
		skipped, taken = cutSegments(segments, c.threshold+1)
		return taken, skipped
	default:
		return segments, nil
	}
}

type accInstruction struct {
	operation accOperation
	condition accCondition
}

func (in accInstruction) image(segments []accSegment) []accSegment {
	taken, skipped := in.condition.split(segments)
	return addSegments(skipped, in.operation.move(taken))
}

func parseAccInstruction(line []byte) (accInstruction, error) {
	fields := bytes.Fields(line)
	var in accInstruction
	operand := fields[4]
	if fields[3][0] == '-' {
		in.operation.reflect = true
		operand = fields[2]
	}
	var err error
	if in.operation.value, err = convert.ScanNumber[int](operand); err != nil || len(fields) == 5 {
		return in, err
	}
	in.condition.comparison = fields[7][0]
	in.condition.threshold, err = convert.ScanNumber[int](fields[8])
	return in, err
}

func cutSegments(segments []accSegment, x int) (below, above []accSegment) {
	for _, s := range segments {
		if s.low < x {
			below = append(below, accSegment{s.low, min(s.high, x-1), s.count})
		}
		if s.high >= x {
			above = append(above, accSegment{max(s.low, x), s.high, s.count})
		}
	}
	return below, above
}

func countAt(segments []accSegment, x int) int {
	i, found := slices.BinarySearchFunc(segments, x, func(s accSegment, x int) int { return cmp.Compare(s.high, x) })
	if found || i < len(segments) && segments[i].low <= x {
		return segments[i].count
	}
	return 0
}

func addSegments(a, b []accSegment) []accSegment {
	var bounds []int
	for _, s := range slices.Concat(a, b) {
		bounds = append(bounds, s.low, s.high+1)
	}
	slices.Sort(bounds)
	bounds = slices.Compact(bounds)
	var sum []accSegment
	for i := range len(bounds) - 1 {
		low := bounds[i]
		if count := countAt(a, low) + countAt(b, low); count > 0 {
			sum = append(sum, accSegment{low, bounds[i+1] - 1, count})
		}
	}
	return sum
}

func runAccProgram(r io.Reader, segments []accSegment) ([]accSegment, error) {
	s := scanner.NewScanner(r, parseAccInstruction)
	for in := range s.Values() {
		segments = in.image(segments)
	}
	return segments, s.Err()
}

const hardCopyItem = 2026

func day11p01(r io.Reader) (string, error) {
	locations, err := runAccProgram(r, []accSegment{{hardCopyItem, hardCopyItem, 1}})
	return strconv.Itoa(locations[0].low), err
}

func day11p02(r io.Reader) (string, error) {
	// Each instruction changes acc by at most its constant, so only starting values
	// within 2026 plus the sum of all constants (about 4.6e14 here) can end at 2026.
	// Half the int range covers that and leaves room to shift without overflow.
	const bound = math.MaxInt / 2
	preimages, err := runAccProgram(r, []accSegment{{-bound, bound, 1}})
	return strconv.Itoa(countAt(preimages, hardCopyItem)), err
}
