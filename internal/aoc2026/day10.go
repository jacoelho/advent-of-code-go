package aoc2026

import (
	"errors"
	"io"
	"iter"
	"strconv"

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

const maxRobots = 12

type fleet [maxRobots]tile

var broadcastDirections = grid.OffsetsNeighbours4[int16]()

func (region shelterRegion) minBroadcasts() (int, error) {
	robots := region.robots()
	n := len(robots)
	var start fleet
	copy(start[:], robots)

	toShelter := region.distancesToShelter()
	farthestFromShelter := func(f fleet) int {
		farthest := 0
		for _, p := range f[:n] {
			farthest = max(farthest, toShelter[p])
		}
		return farthest
	}
	allSheltered := func(f fleet) bool {
		return farthestFromShelter(f) == 0
	}
	broadcast := func(f fleet, yield func(fleet, int) bool) error {
		for _, d := range broadcastDirections {
			next := f
			for i, p := range f[:n] {
				next[i] = region.move(p, d)
			}
			if !yield(next, 1) {
				return nil
			}
		}
		return nil
	}

	broadcasts, _, err := search.AStarDistance(start, allSheltered, broadcast, farthestFromShelter, search.Limits{})
	return broadcasts, err
}

type regionAnswer struct {
	value int
	err   error
}

func productOverRegions(r io.Reader, solve func(shelterRegion) (int, error)) (string, error) {
	blocks, err := scanner.ReadBlocks(r)
	product := 1
	answers := conc.Map(func(block []string) regionAnswer {
		value, err := solve(block)
		return regionAnswer{value: value, err: err}
	}, blocks)
	for _, answer := range answers {
		product *= answer.value
		err = errors.Join(err, answer.err)
	}
	return strconv.Itoa(product), err
}

func day10p01(r io.Reader) (string, error) {
	return productOverRegions(r, func(region shelterRegion) (int, error) {
		return region.minInstructions(), nil
	})
}

func day10p02(r io.Reader) (string, error) {
	return productOverRegions(r, shelterRegion.minBroadcasts)
}
