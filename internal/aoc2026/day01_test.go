package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

const idsExample = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func Test_day01p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(idsExample),
			Want:  "186276",
		},
		{
			Input: aoc.FileInput(t, 2026, 1),
			Want:  "60660620",
		},
	}
	aoc.AOCTest(t, day01p01, tests)
}

func Test_day01p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(idsExample),
			Want:  "193050",
		},
		{
			Input: aoc.FileInput(t, 2026, 1),
			Want:  "506810304",
		},
	}
	aoc.AOCTest(t, day01p02, tests)
}
