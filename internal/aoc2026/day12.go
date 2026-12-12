package aoc2026

import (
	"io"
	"math"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

const (
	doorNorth = iota
	doorEast
	doorSouth
	doorWest
)

const (
	doorCount          = 4
	unreachable        = math.MaxInt
	startRoom          = 'T'
	openTile           = '.'
	workshopExpansions = 8
)

type doorDistances [doorCount][doorCount]int

type workshopRoom struct {
	recursive []string
	mundane   []string
}

func parseWorkshop(r io.Reader) (map[byte]workshopRoom, error) {
	all, err := scanner.ReadBlocks(r)
	blocks := slices.DeleteFunc(all, func(b []string) bool { return len(b) == 0 })
	rooms := make(map[byte]workshopRoom)
	for room := range slices.Chunk(blocks, 3) {
		rooms[room[0][0][len("Room \"")]] = workshopRoom{recursive: room[1], mundane: room[2]}
	}
	return rooms, err
}

var doorOffsets = [doorCount]grid.Position2D[int]{
	doorNorth: grid.NewPosition2D(0, -1),
	doorEast:  grid.NewPosition2D(1, 0),
	doorSouth: grid.NewPosition2D(0, 1),
	doorWest:  grid.NewPosition2D(-1, 0),
}

func doorCell(n, door int) grid.Position2D[int] {
	c, o := n/2, doorOffsets[door]
	return grid.NewPosition2D(c+c*o.X, c+c*o.Y)
}

func oppositeDoor(door int) int {
	return (door + doorCount/2) % doorCount
}

func mundaneDistances(floor []string) doorDistances {
	n := len(floor)
	index := func(p grid.Position2D[int]) int { return p.Y*n + p.X }
	neighbours := func(cell int, yield func(next int)) {
		for p := range grid.Neighbours4(grid.NewPosition2D(cell%n, cell/n)) {
			if p.Within(n, n) && floor[p.Y][p.X] == openTile {
				yield(index(p))
			}
		}
	}
	var doors [doorCount]int
	for b := range doors {
		doors[b] = index(doorCell(n, b))
	}
	var d doorDistances
	for a := range d {
		for b := range d[a] {
			d[a][b] = unreachable
		}
		for cell, distance := range search.BFSIndexed(make([]bool, n*n), []int{doors[a]}, neighbours) {
			if b := slices.Index(doors[:], cell); b >= 0 {
				d[a][b] = distance
			}
		}
	}
	return d
}

func expandedDistances(template []string, children map[byte]doorDistances) doorDistances {
	n := len(template)
	index := func(cell grid.Position2D[int], door int) int { return (cell.Y*n+cell.X)*doorCount + door }
	edges := func(state int, yield func(next, cost int)) {
		door, cell := state%doorCount, grid.NewPosition2D(state/doorCount%n, state/doorCount/n)
		for b, cost := range children[template[cell.Y][cell.X]][door] {
			if b != door && cost != unreachable {
				yield(index(cell, b), cost)
			}
		}
		if next := cell.Add(doorOffsets[door]); next.Within(n, n) {
			yield(index(next, oppositeDoor(door)), 1)
		}
	}
	var doors [doorCount]int
	for b := range doors {
		doors[b] = index(doorCell(n, b), b)
	}
	var d doorDistances
	for a := range d {
		for b := range d[a] {
			d[a][b] = unreachable
		}
		for state, distance := range search.DijkstraIndexed(doorCount*n*n, []int{doors[a]}, edges) {
			if b := slices.Index(doors[:], state); b >= 0 {
				d[a][b] = distance
			}
		}
	}
	return d
}

func day12p01(r io.Reader) (string, error) {
	rooms, err := parseWorkshop(r)
	if err != nil {
		return "", err
	}
	distances := make(map[byte]doorDistances, len(rooms))
	for name, room := range rooms {
		distances[name] = mundaneDistances(room.mundane)
	}
	for range workshopExpansions {
		next := make(map[byte]doorDistances, len(rooms))
		for name, room := range rooms {
			next[name] = expandedDistances(room.recursive, distances)
		}
		distances = next
	}
	workshop := expandedDistances(rooms[startRoom].recursive, distances)
	return strconv.Itoa(workshop[doorWest][doorEast]), nil
}

func day12p02(_ io.Reader) (string, error) {
	return "", nil
}
