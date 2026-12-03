package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

func Test_day03p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`#...#
.....
.....
.....
#...#`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`.#..#
.....
.....
.#..#
.....`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`.....
.....
.##..
.##..
.....`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`#.###
.##.#
##.##
.#.#.
.##.#`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`#..#
.##.
.##.
#..#`),
			Want: "2",
		},
		{
			Input: strings.NewReader(`#...#
.....
..#.#
.....
#.#.#`),
			Want: "2",
		},
		{
			Input: strings.NewReader(`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`),
			Want: "2",
		},
		{
			Input: strings.NewReader(`.##..
.##.#
.....
#.##.
..##.`),
			Want: "2",
		},
		{
			Input: strings.NewReader(`#.#.#
.....
#.#.#
.....
#.#.#`),
			Want: "5",
		},
		{
			Input: strings.NewReader(`#####
#####
#####
#####
#####`),
			Want: "30",
		},
		{
			Input: aoc.FileInput(t, 2026, 3),
			Want:  "336",
		},
	}
	aoc.AOCTest(t, day03p01, tests)
}

func Test_day03p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`#...#
.....
.....
.....
#...#`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`.#...
....#
.....
#....
...#.`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`..#..
.....
#...#
.....
..#..`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`....#..
.......
#......
.......
......#
.......
..#....`),
			Want: "1",
		},
		{
			Input: strings.NewReader(`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`),
			Want: "6",
		},
		{
			Input: strings.NewReader(`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`),
			Want: "6",
		},
		{
			Input: strings.NewReader(`#.###
.##.#
##.##
.#.#.
.##.#`),
			Want: "5",
		},
		{
			Input: strings.NewReader(`#######
#######
#######
#######
#######
#######
#######`),
			Want: "196",
		},
		{
			Input: aoc.FileInput(t, 2026, 3),
			Want:  "1548",
		},
	}
	aoc.AOCTest(t, day03p02, tests)
}
