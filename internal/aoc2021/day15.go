package aoc2021

import (
	"fmt"
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

func lowestRisk(r io.Reader, factor int) (int, error) {
	base, err := grid.ReadBytes(r, "123456789")
	if err != nil {
		return 0, err
	}
	baseRisks, baseWidth, baseHeight := base.Cells(), base.Width(), base.Height()
	width, height := baseWidth*factor, baseHeight*factor
	edges := func(index int, yield func(next, cost int)) {
		point := grid.Position2D[int]{X: index % width, Y: index / width}
		for next := range grid.Neighbours4(point) {
			if next.Within(width, height) {
				risk := (int(baseRisks[(next.Y%baseHeight)*baseWidth+next.X%baseWidth]-'0')+next.X/baseWidth+next.Y/baseHeight-1)%9 + 1
				yield(next.Y*width+next.X, risk)
			}
		}
	}
	for index, cost := range search.DijkstraIndexed(width*height, []int{0}, edges) {
		if index == width*height-1 {
			return cost, nil
		}
	}
	return 0, fmt.Errorf("risk destination is unreachable")
}

func day15p01(r io.Reader) (string, error) {
	risk, err := lowestRisk(r, 1)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(risk), nil
}

func day15p02(r io.Reader) (string, error) {
	risk, err := lowestRisk(r, 5)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(risk), nil
}
