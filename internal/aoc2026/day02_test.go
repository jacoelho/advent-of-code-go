package aoc2026

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)

func Test_day02p01(t *testing.T) {
	tests := []aoc.TestInput{
		{Input: strings.NewReader("obbvb"), Want: "16"},
		{Input: strings.NewReader("roygbv"), Want: "11"},
		{Input: strings.NewReader("vbgyor"), Want: "30"},
		{Input: strings.NewReader("vvvvvv"), Want: "35"},
		{Input: aoc.FileInput(t, 2026, 2), Want: "3769"},
	}
	aoc.AOCTest(t, day02p01, tests)
}

func Test_day02p02(t *testing.T) {
	tests := []aoc.TestInput{
		{Input: strings.NewReader("vrvbvg"), Want: "33"},
		{Input: strings.NewReader("groovyyoyo"), Want: "55"},
		{Input: strings.NewReader("roygbvroygbvroygbv"), Want: "103"},
		{Input: aoc.FileInput(t, 2026, 2), Want: "6175"},
	}
	aoc.AOCTest(t, day02p02, tests)
}
