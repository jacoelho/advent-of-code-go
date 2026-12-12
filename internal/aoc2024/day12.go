package aoc2024

import (
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

func parseGardenPlots(r io.Reader) ([][]byte, error) {
	g, err := grid.ReadBytes(r, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	if err != nil {
		return nil, err
	}
	return g.Rows(), nil
}

// day12Directions lists the orthogonal directions in rotation order, so each
// entry and its successor form the two sides of one corner.
var day12Directions = [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// day12FencePrices returns the total price of all regions using perimeter and
// using the number of sides, which equals the number of corners.
func day12FencePrices(plots [][]byte) (int, int) {
	height, width := len(plots), len(plots[0])
	samePlant := func(x, y int, plant byte) bool {
		return x >= 0 && x < width && y >= 0 && y < height && plots[y][x] == plant
	}
	neighbours := func(state int, yield func(int)) {
		x, y := state%width, state/width
		for _, d := range day12Directions {
			if samePlant(x+d[0], y+d[1], plots[y][x]) {
				yield((y+d[1])*width + x + d[0])
			}
		}
	}
	seen := make([]bool, width*height)
	var perimeterPrice, sidesPrice int
	for startY, row := range plots {
		for startX, plant := range row {
			start := startY*width + startX
			if seen[start] {
				continue
			}
			var area, perimeter, corners int
			for cell := range search.BFSIndexed(seen, []int{start}, neighbours) {
				x, y := cell%width, cell/width
				area++
				for i, d := range day12Directions {
					a := samePlant(x+d[0], y+d[1], plant)
					if !a {
						perimeter++
					}
					e := day12Directions[(i+1)%4]
					b := samePlant(x+e[0], y+e[1], plant)
					diagonal := samePlant(x+d[0]+e[0], y+d[1]+e[1], plant)
					if !a && !b || a && b && !diagonal {
						corners++
					}
				}
			}
			perimeterPrice += area * perimeter
			sidesPrice += area * corners
		}
	}
	return perimeterPrice, sidesPrice
}

func day12p01(r io.Reader) (string, error) {
	plots, err := parseGardenPlots(r)
	if err != nil {
		return "", err
	}
	perimeterPrice, _ := day12FencePrices(plots)
	return strconv.Itoa(perimeterPrice), nil
}

func day12p02(r io.Reader) (string, error) {
	plots, err := parseGardenPlots(r)
	if err != nil {
		return "", err
	}
	_, sidesPrice := day12FencePrices(plots)
	return strconv.Itoa(sidesPrice), nil
}
