package aoc2023

import (
	"fmt"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

type heatGrid struct {
	width, height int
	cells         []byte
}

func parseHeatGrid(r io.Reader) (heatGrid, error) {
	g, err := grid.ReadBytes(r, "0123456789")
	if err != nil {
		return heatGrid{}, err
	}
	cells := g.Cells()
	for i := range cells {
		cells[i] -= '0'
	}
	return heatGrid{width: g.Width(), height: g.Height(), cells: cells}, nil
}

func minimumHeat(heatMap heatGrid, minSteps, maxSteps int) (int, error) {
	// A state ends a legal stride; its parity selects the next, perpendicular axis.
	edges := func(index int, yield func(next, cost int)) {
		cell := index / 2
		dx, dy := 1, 0
		if index%2 == 1 {
			dx, dy = 0, 1
		}
		nextAxis := 1 - index%2
		for _, sign := range []int{-1, 1} {
			x, y := cell%heatMap.width, cell/heatMap.width
			heat := 0
			for length := 1; length <= maxSteps; length++ {
				x += sign * dx
				y += sign * dy
				if x < 0 || x >= heatMap.width || y < 0 || y >= heatMap.height {
					break
				}
				next := y*heatMap.width + x
				heat += int(heatMap.cells[next])
				if length < minSteps {
					continue
				}
				yield(2*next+nextAxis, heat)
			}
		}
	}
	for index, heat := range search.DijkstraIndexed(2*len(heatMap.cells), []int{0, 1}, edges) {
		if cell := index / 2; cell == len(heatMap.cells)-1 && (cell != 0 || minSteps == 1) {
			return heat, nil
		}
	}
	return 0, fmt.Errorf("heat-grid destination is unreachable with strides %d..%d", minSteps, maxSteps)
}

func crucibleHeat(r io.Reader, minSteps, maxSteps int) (string, error) {
	heatMap, err := parseHeatGrid(r)
	if err != nil {
		return "", err
	}
	heat, err := minimumHeat(heatMap, minSteps, maxSteps)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(heat), nil
}

func day17p01(r io.Reader) (string, error) {
	return crucibleHeat(r, 1, 3)
}

func day17p02(r io.Reader) (string, error) {
	return crucibleHeat(r, 4, 10)
}
