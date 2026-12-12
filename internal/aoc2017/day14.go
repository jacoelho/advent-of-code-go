package aoc2017

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

type diskGrid [128][128]bool

func diskUsage(r io.Reader) (diskGrid, error) {
	key, err := io.ReadAll(r)
	if err != nil {
		return diskGrid{}, err
	}

	key = bytes.TrimSpace(key)
	if len(key) == 0 || bytes.ContainsAny(key, " \t\r\n") {
		return diskGrid{}, fmt.Errorf("invalid disk key")
	}

	var grid diskGrid
	for row := range grid {
		input := append(bytes.Clone(key), '-')
		input = strconv.AppendInt(input, int64(row), 10)
		hash := knotHash(input)
		for column := range grid[row] {
			grid[row][column] = hash[column/8]&(1<<(7-column%8)) != 0
		}
	}

	return grid, nil
}

func diskRegions(disk diskGrid) int {
	const size = len(disk)
	neighbours := func(state int, yield func(int)) {
		for n := range grid.Neighbours4(grid.NewPosition2D(state%size, state/size)) {
			if n.Within(size, size) && disk[n.Y][n.X] {
				yield(n.Y*size + n.X)
			}
		}
	}
	visited := make([]bool, size*size)
	regions := 0
	for y := range disk {
		for x, used := range disk[y] {
			start := y*size + x
			if !used || visited[start] {
				continue
			}
			regions++
			for range search.BFSIndexed(visited, []int{start}, neighbours) {
			}
		}
	}
	return regions
}

func day14p01(r io.Reader) (string, error) {
	grid, err := diskUsage(r)
	if err != nil {
		return "", err
	}

	used := 0
	for _, row := range grid {
		for _, occupied := range row {
			if occupied {
				used++
			}
		}
	}

	return strconv.Itoa(used), nil
}

func day14p02(r io.Reader) (string, error) {
	grid, err := diskUsage(r)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(diskRegions(grid)), nil
}
