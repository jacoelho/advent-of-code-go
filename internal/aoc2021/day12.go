package aoc2021

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

type caveSystem struct {
	neighbours []collections.Set[int]
	small      []uint64
	start, end int
}

func parseCaves(r io.Reader) (caveSystem, error) {
	var caves caveSystem
	ids := make(map[string]int)
	var names []string
	id := func(name string) int {
		if existing, ok := ids[name]; ok {
			return existing
		}
		index := len(names)
		ids[name] = index
		names = append(names, name)
		caves.neighbours = append(caves.neighbours, collections.NewSet[int]())
		return index
	}
	s := bufio.NewScanner(r)
	for s.Scan() {
		left, right, ok := strings.Cut(s.Text(), "-")
		if !ok || left == "" || right == "" {
			return caves, fmt.Errorf("invalid cave connection %q", s.Text())
		}
		a, b := id(left), id(right)
		caves.neighbours[a].Add(b)
		caves.neighbours[b].Add(a)
	}
	if err := s.Err(); err != nil {
		return caves, err
	}
	var startOK, endOK bool
	caves.start, startOK = ids["start"]
	caves.end, endOK = ids["end"]
	if !startOK || !endOK {
		return caves, fmt.Errorf("cave system requires start and end")
	}
	caves.small = make([]uint64, len(names))
	bits := 0
	for i, name := range names {
		lower := strings.Trim(name, "abcdefghijklmnopqrstuvwxyz") == ""
		if !lower && strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return caves, fmt.Errorf("cave name %q must be all lowercase or all uppercase letters", name)
		}
		if i != caves.start && i != caves.end && lower {
			if bits == 64 {
				return caves, fmt.Errorf("cave system exceeds 64 small caves")
			}
			caves.small[i] = uint64(1) << bits
			bits++
		}
	}
	return caves, nil
}

type caveVisit struct {
	cave    int
	visited uint64
	doubled bool
}

func cavePaths(r io.Reader, smallVisitLimit int) (uint64, error) {
	caves, err := parseCaves(r)
	if err != nil {
		return 0, err
	}
	parents, endings := exploreCaveVisits(caves, smallVisitLimit)
	useful, usefulCount := statesReachingEnd(parents, endings)
	return countCavePaths(parents, endings, useful, usefulCount)
}

func exploreCaveVisits(caves caveSystem, smallVisitLimit int) ([][]int, []int) {
	initial := caveVisit{cave: caves.start, doubled: smallVisitLimit == 1}
	states := []caveVisit{initial}
	ids := map[caveVisit]int{initial: 0}
	parents := [][]int{nil}
	var endings []int
	for index := 0; index < len(states); index++ {
		current := states[index]
		if current.cave == caves.end {
			endings = append(endings, index)
			continue
		}
		for next := range caves.neighbours[current.cave] {
			visit, ok := caves.step(current, next)
			if !ok {
				continue
			}
			target, known := ids[visit]
			if !known {
				target = len(states)
				ids[visit] = target
				states = append(states, visit)
				parents = append(parents, nil)
			}
			parents[target] = append(parents[target], index)
		}
	}
	return parents, endings
}

func (caves caveSystem) step(current caveVisit, next int) (caveVisit, bool) {
	if next == caves.start {
		return caveVisit{}, false
	}
	visit := current
	visit.cave = next
	bit := caves.small[next]
	switch {
	case bit == 0:
	case visit.visited&bit == 0:
		visit.visited |= bit
	case visit.doubled:
		return caveVisit{}, false
	default:
		visit.doubled = true
	}
	return visit, true
}

// Only cycles that can still reach end create infinitely many complete routes.
func statesReachingEnd(parents [][]int, endings []int) ([]bool, int) {
	useful := make([]bool, len(parents))
	queue := append([]int(nil), endings...)
	for _, ending := range endings {
		useful[ending] = true
	}
	for head := 0; head < len(queue); head++ {
		for _, parent := range parents[queue[head]] {
			if !useful[parent] {
				useful[parent] = true
				queue = append(queue, parent)
			}
		}
	}
	return useful, len(queue)
}

func countCavePaths(parents [][]int, endings []int, useful []bool, usefulCount int) (uint64, error) {
	pending := make([]int, len(parents))
	for target, sources := range parents {
		if !useful[target] {
			continue
		}
		for _, source := range sources {
			if useful[source] {
				pending[source]++
			}
		}
	}
	paths := make([]uint64, len(parents))
	queue := make([]int, 0, usefulCount)
	for _, ending := range endings {
		paths[ending] = 1
		queue = append(queue, ending)
	}
	for head := 0; head < len(queue); head++ {
		child := queue[head]
		for _, parent := range parents[child] {
			if !useful[parent] {
				continue
			}
			sum, ok := xmath.CheckedAdd(paths[parent], paths[child])
			if !ok {
				return 0, fmt.Errorf("cave path count overflows uint64")
			}
			paths[parent] = sum
			pending[parent]--
			if pending[parent] == 0 {
				queue = append(queue, parent)
			}
		}
	}
	if len(queue) != usefulCount {
		return 0, fmt.Errorf("cave system has infinitely many routes to end")
	}
	return paths[0], nil
}

func day12p01(r io.Reader) (string, error) {
	paths, err := cavePaths(r, 1)
	if err != nil {
		return "", err
	}
	return strconv.FormatUint(paths, 10), nil
}

func day12p02(r io.Reader) (string, error) {
	paths, err := cavePaths(r, 2)
	if err != nil {
		return "", err
	}
	return strconv.FormatUint(paths, 10), nil
}
