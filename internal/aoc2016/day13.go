package aoc2016

import (
	"bytes"
	"fmt"
	"io"
	"iter"
	"math/bits"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
	"github.com/jacoelho/advent-of-code-go/pkg/xiter"
)

var officeStart = grid.Position2D[int]{X: 1, Y: 1}

func officeNeighbours(r io.Reader) (func(grid.Position2D[int]) iter.Seq[grid.Position2D[int]], error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	favorite, err := convert.ScanNumber[int32](bytes.TrimSpace(data))
	if err != nil || favorite < 0 {
		return nil, fmt.Errorf("invalid favorite number %q", data)
	}
	isOpen := func(p grid.Position2D[int]) bool {
		if p.X < 0 || p.Y < 0 {
			return false
		}
		x, y := uint64(p.X), uint64(p.Y)
		value := x*x + 3*x + 2*x*y + y + y*y + uint64(favorite)
		return bits.OnesCount64(value)%2 == 0
	}
	if !isOpen(officeStart) {
		return nil, fmt.Errorf("maze starting position is a wall")
	}
	return func(p grid.Position2D[int]) iter.Seq[grid.Position2D[int]] {
		return xiter.From(grid.Neighbours4(p)).Filter(isOpen).All()
	}, nil
}

func day13p01(r io.Reader) (string, error) {
	neighbours, err := officeNeighbours(r)
	if err != nil {
		return "", err
	}
	distance := search.BFSDistanceTo(officeStart, grid.Position2D[int]{X: 31, Y: 39}, neighbours)
	if distance < 0 {
		return "", fmt.Errorf("maze destination is unreachable")
	}
	return strconv.Itoa(distance), nil
}

func day13p02(r io.Reader) (string, error) {
	neighbours, err := officeNeighbours(r)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(search.BFSDistancesWithin(officeStart, 50, neighbours))), nil
}
