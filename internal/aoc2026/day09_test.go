package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

func Test_day09p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`...#..
......
F...F.
L..7..
......
...#..
`),
			Want: "290521",
		},
		{
			Input: strings.NewReader(`F-7
|#|
L-J
`),
			Want: "50104",
		},
		{
			Input: strings.NewReader(`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`),
			Want: "1853455",
		},
		{
			Input: aoc.FileInput(t, 2026, 9),
			Want:  "7906715229",
		},
	}
	aoc.AOCTest(t, day09p01, tests)
}

func Test_day09p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`...#..
......
F...F.
L..7..
......
...#..
`),
			Want: "662985",
		},
		{
			Input: strings.NewReader(`..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`),
			Want: "2663193",
		},
		{
			Input: aoc.FileInput(t, 2026, 9),
			Want:  "8701865606",
		},
	}
	aoc.AOCTest(t, day09p02, tests)
}
