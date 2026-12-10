package aoc2026

import (
	"errors"
	"io"
	"iter"
	"math"
	"math/bits"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/conc"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

type tile = grid.Position2D[int16]

type shelterRegion []string

func (region shelterRegion) open(p tile) bool {
	return region[p.Y][p.X] != '#'
}

func (region shelterRegion) tilesWith(c byte) []tile {
	var found []tile
	for y, row := range region {
		for x := range len(row) {
			if row[x] == c {
				found = append(found, grid.NewPosition2D(int16(x), int16(y)))
			}
		}
	}
	return found
}

func (region shelterRegion) robots() []tile {
	return region.tilesWith('@')
}

func (region shelterRegion) shelters() []tile {
	return region.tilesWith('S')
}

func (region shelterRegion) neighbours(p tile) iter.Seq[tile] {
	return func(yield func(tile) bool) {
		for q := range grid.Neighbours4(p) {
			if region.open(q) && !yield(q) {
				return
			}
		}
	}
}

func (region shelterRegion) distancesToShelter() map[tile]int {
	return search.BFSDistancesFrom(region.shelters(), region.neighbours)
}

func (region shelterRegion) minInstructions() int {
	toShelter := region.distancesToShelter()
	total := 0
	for _, robot := range region.robots() {
		total += toShelter[robot]
	}
	return total
}

func (region shelterRegion) move(p, d tile) tile {
	if q := p.Add(d); region.open(q) {
		return q
	}
	return p
}

type robotMaze struct {
	start     int
	toShelter []int
	moves     [4][]int
}

func (region shelterRegion) robotMaze(robot tile, toShelter map[tile]int) robotMaze {
	index := search.BFSDistancesFrom([]tile{robot}, region.neighbours)
	tiles := make([]tile, 0, len(index))
	for p := range index {
		index[p] = len(tiles)
		tiles = append(tiles, p)
	}
	m := robotMaze{start: index[robot], toShelter: make([]int, len(tiles))}
	for i, p := range tiles {
		m.toShelter[i] = toShelter[p]
	}
	for d, offset := range grid.OffsetsNeighbours4[int16]() {
		m.moves[d] = make([]int, len(tiles))
		for i, p := range tiles {
			m.moves[d][i] = index[region.move(p, offset)]
		}
	}
	return m
}

func (m robotMaze) size() int {
	return len(m.toShelter)
}

func (m robotMaze) shelter() int {
	return slices.Index(m.toShelter, 0)
}

func (m robotMaze) arrivals() [4][][]int {
	var from [4][][]int
	for d := range from {
		from[d] = make([][]int, m.size())
		for p, q := range m.moves[d] {
			from[d][q] = append(from[d][q], p)
		}
	}
	return from
}

func pairBroadcasts(a, b robotMaze) []int {
	pairIndex := func(p, q int) int { return p*b.size() + q }
	arrivalsA, arrivalsB := a.arrivals(), b.arrivals()
	const unreached = math.MaxInt
	broadcasts := make([]int, a.size()*b.size())
	for i := range broadcasts {
		broadcasts[i] = unreached
	}
	goal := pairIndex(a.shelter(), b.shelter())
	broadcasts[goal] = 0
	queue := collections.NewDeque[int](len(broadcasts))
	queue.PushBack(goal)
	for current, ok := queue.PopFront(); ok; current, ok = queue.PopFront() {
		p, q := current/b.size(), current%b.size()
		for d := range arrivalsA {
			for _, fromP := range arrivalsA[d][p] {
				for _, fromQ := range arrivalsB[d][q] {
					if prev := pairIndex(fromP, fromQ); broadcasts[prev] == unreached {
						broadcasts[prev] = broadcasts[current] + 1
						queue.PushBack(prev)
					}
				}
			}
		}
	}
	return broadcasts
}

type fleet uint64

type robot struct {
	robotMaze
	shift uint
	mask  fleet
}

func (r robot) in(f fleet) int {
	return int(f >> r.shift & r.mask)
}

func (r robot) placed(p int) fleet {
	return fleet(p) << r.shift
}

func (region shelterRegion) fleet() ([]robot, fleet) {
	toShelter := region.distancesToShelter()
	var robots []robot
	var start fleet
	var shift uint
	for _, p := range region.robots() {
		m := region.robotMaze(p, toShelter)
		width := uint(bits.Len(uint(m.size() - 1)))
		r := robot{robotMaze: m, shift: shift, mask: 1<<width - 1}
		robots = append(robots, r)
		start |= r.placed(m.start)
		shift += width
	}
	return robots, start
}

type pairBound struct {
	a, b       robot
	broadcasts []int
}

func (pb pairBound) in(f fleet) int {
	return pb.broadcasts[pb.a.in(f)*pb.b.size()+pb.b.in(f)]
}

func pairBounds(robots []robot) []pairBound {
	if len(robots) <= 2 {
		return nil
	}
	var bounds []pairBound
	for i, a := range robots {
		for _, b := range robots[i+1:] {
			bounds = append(bounds, pairBound{a, b, pairBroadcasts(a.robotMaze, b.robotMaze)})
		}
	}
	return bounds
}

func (region shelterRegion) minBroadcasts() (int, error) {
	robots, start := region.fleet()
	pairs := pairBounds(robots)

	lowerBound := func(f fleet) int {
		bound := 0
		for _, r := range robots {
			bound = max(bound, r.toShelter[r.in(f)])
		}
		for _, pb := range pairs {
			bound = max(bound, pb.in(f))
		}
		return bound
	}
	allSheltered := func(f fleet) bool {
		for _, r := range robots {
			if r.toShelter[r.in(f)] != 0 {
				return false
			}
		}
		return true
	}
	broadcast := func(f fleet, yield func(fleet, int) bool) error {
		for d := range 4 {
			var next fleet
			for _, r := range robots {
				next |= r.placed(r.moves[d][r.in(f)])
			}
			if !yield(next, 1) {
				return nil
			}
		}
		return nil
	}

	broadcasts, _, err := search.AStarDistance(start, allSheltered, broadcast, lowerBound, search.Limits{})
	return broadcasts, err
}

func productOverRegions(r io.Reader, solve func(shelterRegion) (int, error)) (string, error) {
	blocks, err := scanner.ReadBlocks(r)
	values, solveErr := conc.Map(func(block []string) (int, error) { return solve(block) }, blocks)
	product := 1
	for _, value := range values {
		product *= value
	}
	return strconv.Itoa(product), errors.Join(err, solveErr)
}

func day10p01(r io.Reader) (string, error) {
	return productOverRegions(r, func(region shelterRegion) (int, error) {
		return region.minInstructions(), nil
	})
}

func day10p02(r io.Reader) (string, error) {
	return productOverRegions(r, shelterRegion.minBroadcasts)
}
