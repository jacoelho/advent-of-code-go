package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

func Test_day08p01(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`),
			Want: "dceacbed",
		},
		{
			Input: aoc.FileInput(t, 2026, 8),
			Want:  "qckhtgkcntgrrkhh",
		},
	}
	aoc.AOCTest(t, day08p01, tests)
}

func Test_day08p02(t *testing.T) {
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(`Seed: abcde
Password start: 60
Password length: 8`),
			Want: "edebcaac",
		},
		{
			Input: aoc.FileInput(t, 2026, 8),
			Want:  "kgthkrqtncthkrqc",
		},
	}
	aoc.AOCTest(t, day08p02, tests)
}
