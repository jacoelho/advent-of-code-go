package aoc2022

import (
	"errors"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

func hillDistance(r io.Reader, anyStart bool) (string, error) {
	hill, err := grid.ReadBytes(r, "SEabcdefghijklmnopqrstuvwxyz")
	if err != nil {
		return "", err
	}
	startPosition, err := hill.Find('S')
	if err != nil {
		return "", err
	}
	endPosition, err := hill.Find('E')
	if err != nil {
		return "", err
	}
	heights := hill.Cells()
	start, end := hill.Index(startPosition), hill.Index(endPosition)
	heights[start], heights[end] = 'a', 'z'
	down := func(at int, yield func(int)) {
		for next := range hill.Neighbours4(hill.Position(at)) {
			if index := hill.Index(next); int(heights[at])-int(heights[index]) <= 1 {
				yield(index)
			}
		}
	}
	for at, distance := range search.BFSIndexed(make([]bool, len(heights)), []int{end}, down) {
		if at == start || anyStart && heights[at] == 'a' {
			return strconv.Itoa(distance), nil
		}
	}
	return "", errors.New("hill destination is unreachable")
}

func day12p01(r io.Reader) (string, error) {
	return hillDistance(r, false)
}

func day12p02(r io.Reader) (string, error) {
	return hillDistance(r, true)
}
