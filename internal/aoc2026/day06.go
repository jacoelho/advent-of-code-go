package aoc2026

import (
	"fmt"
	"io"
	"iter"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/xiter"
)

type lightID uint32

type lightWires struct {
	to    [4]lightID
	count uint8
}

func (w *lightWires) add(light lightID) {
	w.to[w.count] = light
	w.count++
}

type lightGrid []lightWires

func (g lightGrid) neighbours(light lightID) iter.Seq[lightID] {
	return slices.Values(g[light].to[:g[light].count])
}

func (g lightGrid) wire(a, b lightID) lightGrid {
	wired := g
	if n := int(max(a, b)) + 1; n > len(wired) {
		wired = append(wired, make([]lightWires, n-len(wired))...)
	}
	wired[a].add(b)
	wired[b].add(a)
	return wired
}

func (g lightGrid) claimNeighbour(light lightID, seen collections.BitSet[lightID], include func(lightID) bool) (lightID, bool) {
	for next := range g.neighbours(light) {
		if !seen.Contains(next) && include(next) {
			seen.Add(next)
			return next, true
		}
	}
	return 0, false
}

func (g lightGrid) isCorner(light lightID) bool {
	return g[light].count == 2
}

func (g lightGrid) onBorder(light lightID) bool {
	return g[light].count < 4
}

func (g lightGrid) topRow(seen collections.BitSet[lightID]) []lightID {
	corner := lightID(slices.IndexFunc(g, func(w lightWires) bool { return w.count == 2 }))
	seen.Add(corner)
	row := []lightID{corner}
	for {
		light, _ := g.claimNeighbour(row[len(row)-1], seen, g.onBorder)
		row = append(row, light)
		if g.isCorner(light) {
			return row
		}
	}
}

func (g lightGrid) rows() iter.Seq[[]lightID] {
	return func(yield func([]lightID) bool) {
		seen := collections.NewBitSet[lightID](len(g))
		anyLight := func(lightID) bool { return true }
		row := g.topRow(seen)
		next := make([]lightID, len(row))
		for yield(row) {
			for i, above := range row {
				below, ok := g.claimNeighbour(above, seen, anyLight)
				if !ok {
					return
				}
				next[i] = below
			}
			row, next = next, row
		}
	}
}

func (g lightGrid) middle() lightID {
	for y, row := range xiter.Enumerate(g.rows()) {
		if y == len(row)/2 {
			return row[y]
		}
	}
	return 0
}

func (g lightGrid) positions(lights []lightID) map[lightID]grid.Position2D[int] {
	wanted := collections.NewBitSet[lightID](len(g))
	for _, l := range lights {
		wanted.Add(l)
	}
	found := make(map[lightID]grid.Position2D[int], len(lights))
	for y, row := range xiter.Enumerate(g.rows()) {
		for x, light := range row {
			if wanted.Contains(light) {
				found[light] = grid.NewPosition2D(x, y)
			}
		}
	}
	return found
}

type gridOrientation func(grid.Position2D[int]) grid.Position2D[int]

func gridOrientations() iter.Seq[gridOrientation] {
	return func(yield func(gridOrientation) bool) {
		for _, mirrored := range []bool{false, true} {
			for turns := range 4 {
				orient := func(p grid.Position2D[int]) grid.Position2D[int] {
					if mirrored {
						p.X = -p.X
					}
					for range turns {
						p = p.TurnRight()
					}
					return p
				}
				if !yield(orient) {
					return
				}
			}
		}
	}
}

type lightPlacement struct {
	light lightID
	at    grid.Position2D[int]
}

func readLightGrid(r io.Reader) (lightGrid, error) {
	var numbers []int
	s := scanner.NewScanner(r, func(line []byte) ([]int, error) {
		numbers = convert.AppendDigits(numbers[:0], line)
		return numbers, nil
	})
	var g lightGrid
	for wired := range s.Values() {
		for _, other := range wired[1:] {
			g = g.wire(lightID(wired[0]), lightID(other))
		}
	}
	return g, s.Err()
}

func placeLight(r io.Reader, placed []lightPlacement, light lightID) (string, error) {
	g, err := readLightGrid(r)
	if err != nil {
		return "", err
	}
	lights := []lightID{light}
	for _, p := range placed {
		lights = append(lights, p.light)
	}
	local := g.positions(lights)
	anchor := local[placed[0].light]
	for orient := range gridOrientations() {
		place := func(l lightID) grid.Position2D[int] {
			return placed[0].at.Add(orient(local[l].Sub(anchor)))
		}
		misplaced := func(p lightPlacement) bool { return place(p.light) != p.at }
		if !slices.ContainsFunc(placed, misplaced) {
			at := place(light)
			return fmt.Sprintf("%d,%d", at.X, at.Y), nil
		}
	}
	return "", fmt.Errorf("no orientation places lights %v", placed)
}

func day06p01(r io.Reader) (string, error) {
	g, err := readLightGrid(r)
	return strconv.Itoa(int(g.middle())), err
}

func day06p02(r io.Reader) (string, error) {
	return placeLight(r, []lightPlacement{
		{1, grid.NewPosition2D(47, 30)},
		{2, grid.NewPosition2D(29, 59)},
		{3, grid.NewPosition2D(56, 35)},
	}, 2026)
}
