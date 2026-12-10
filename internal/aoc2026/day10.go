package aoc2026

import (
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

func (g shelterRegion) open(p tile) bool {
	return g[p.Y][p.X] != '#'
}

func (g shelterRegion) find(c byte) []tile {
	var found []tile
	for y, row := range g {
		for x := range len(row) {
			if row[x] == c {
				found = append(found, grid.NewPosition2D(int16(x), int16(y)))
			}
		}
	}
	return found
}

func (g shelterRegion) neighbours(p tile) iter.Seq[tile] {
	return func(yield func(tile) bool) {
		for q := range grid.Neighbours4(p) {
			if g.open(q) && !yield(q) {
				return
			}
		}
	}
}

func (g shelterRegion) shelterDistances() map[tile]int {
	return search.BFSDistancesFrom(g.find('S'), g.neighbours)
}

func (g shelterRegion) minInstructions() int {
	dist := g.shelterDistances()
	total := 0
	for _, robot := range g.find('@') {
		total += dist[robot]
	}
	return total
}

func (g shelterRegion) step(p, d tile) tile {
	if q := p.Add(d); g.open(q) {
		return q
	}
	return p
}

const maxRobots = 12

type fleet [maxRobots]tile

var broadcastDirections = grid.OffsetsNeighbours4[int16]()

func (g shelterRegion) minBroadcasts() int {
	robots := g.find('@')
	var start fleet
	copy(start[:], robots)

	dist := g.shelterDistances()
	remaining := func(f fleet) int {
		farthest := 0
		for _, p := range f[:len(robots)] {
			farthest = max(farthest, dist[p])
		}
		return farthest
	}
	sheltered := func(f fleet) bool { return remaining(f) == 0 }
	broadcast := func(f fleet, yield func(fleet, int) bool) error {
		for _, d := range broadcastDirections {
			next := f
			for i, p := range f[:len(robots)] {
				next[i] = g.step(p, d)
			}
			if !yield(next, 1) {
				return nil
			}
		}
		return nil
	}

	instructions, _, _ := search.AStarDistance(start, sheltered, broadcast, remaining, search.Limits{})
	return instructions
}

func regionsProduct(r io.Reader, instructions func(shelterRegion) int) (string, error) {
	blocks, err := scanner.ReadBlocks(r)
	regions := make([]shelterRegion, len(blocks))
	for i, block := range blocks {
		regions[i] = block
	}
	product := 1
	for _, n := range conc.Map(instructions, regions) {
		product *= n
	}
	return strconv.Itoa(product), err
}

func day10p01(r io.Reader) (string, error) {
	return regionsProduct(r, shelterRegion.minInstructions)
}

func day10p02(r io.Reader) (string, error) {
	return regionsProduct(r, shelterRegion.minBroadcasts)
}
