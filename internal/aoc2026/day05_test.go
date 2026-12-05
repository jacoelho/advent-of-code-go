package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

func Test_day05p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`),
			Want:  "4268",
		},
		{
			Input: aoc.FileInput(t, 2026, 5),
			Want:  "23672",
		},
	}
	aoc.AOCTest(t, day05p01, tests)
}

func Test_day05p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`[9] [*9] [/2] [1->9] [oct] [bksp]`),
			Want:  "35332647",
		},
		{
			Input: aoc.FileInput(t, 2026, 5),
			Want:  "40676585",
		},
	}
	aoc.AOCTest(t, day05p02, tests)
}
