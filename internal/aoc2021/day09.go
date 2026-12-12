package aoc2021

import (
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

func day09p01(r io.Reader) (string, error) {
	heights, err := grid.ReadBytes(r, "0123456789")
	if err != nil {
		return "", err
	}
	risk := 0
	for index, height := range heights.Cells() {
		low := true
		for neighbour := range heights.Neighbours4(heights.Position(index)) {
			if heights.At(neighbour) <= height {
				low = false
				break
			}
		}
		if low {
			risk += int(height-'0') + 1
		}
	}
	return strconv.Itoa(risk), nil
}

func day09p02(r io.Reader) (string, error) {
	heights, err := grid.ReadBytes(r, "0123456789")
	if err != nil {
		return "", err
	}
	neighbours := func(index int, yield func(int)) {
		for n := range heights.Neighbours4(heights.Position(index)) {
			if heights.At(n) != '9' {
				yield(heights.Index(n))
			}
		}
	}
	visited := make([]bool, len(heights.Cells()))
	var sizes []int
	for start, height := range heights.Cells() {
		if height == '9' || visited[start] {
			continue
		}
		size := 0
		for range search.BFSIndexed(visited, []int{start}, neighbours) {
			size++
		}
		sizes = append(sizes, size)
	}
	if len(sizes) < 3 {
		return "", fmt.Errorf("heightmap has fewer than three basins")
	}
	slices.Sort(sizes)
	last := len(sizes) - 1
	return strconv.Itoa(sizes[last] * sizes[last-1] * sizes[last-2]), nil
}
