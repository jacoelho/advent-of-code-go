package aoc2026

import (
	"io"
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
)

func Test_day06p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`),
			Want: "6",
		},
		{
			Input: aoc.FileInput(t, 2026, 6),
			Want:  "1313",
		},
	}
	aoc.AOCTest(t, day06p01, tests)
}

func Test_day06p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: aoc.FileInput(t, 2026, 6),
			Want:  "46,56",
		},
	}
	aoc.AOCTest(t, day06p02, tests)
}

func Test_placeLight(t *testing.T) {
	placeLightSeven := func(r io.Reader) (string, error) {
		return placeLight(r, []lightPlacement{
			{1, grid.NewPosition2D(11, 20)},
			{2, grid.NewPosition2D(10, 22)},
			{3, grid.NewPosition2D(12, 20)},
		}, 7)
	}
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`),
			Want: "12,22",
		},
	}
	aoc.AOCTest(t, placeLightSeven, tests)
}
