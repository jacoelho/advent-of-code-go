package aoc2026

import (
	"bufio"
	"io"
	"iter"
	"strconv"
	"strings"

	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

const (
	waypointColors = "roygbv"
	ringSize       = len(waypointColors)
)

var startColor = colorOf('r')

func colorOf(instruction byte) int {
	return strings.IndexByte(waypointColors, instruction)
}

func travelDistance(from, to int) int {
	return xmath.Modulo(to-from-1, ringSize) + 1
}

func scanInstructions(data []byte, atEOF bool) (int, []byte, error) {
	advance, token, err := bufio.ScanBytes(data, atEOF)
	if string(token) == "\n" {
		token = nil
	}
	return advance, token, err
}

func newProgramScanner(r io.Reader) *scanner.Scanner[int] {
	return scanner.NewScannerWithSplit(r, scanInstructions, func(b []byte) (int, error) {
		return colorOf(b[0]), nil
	})
}

func programDistance(program iter.Seq[int]) int {
	var total int
	at := startColor
	for next := range program {
		total += travelDistance(at, next)
		at = next
	}
	return total
}

func bestRearrangedDistance(program iter.Seq[int]) int {
	var count, farthestBack int
	for color := range program {
		count++
		farthestBack = max(farthestBack, xmath.Modulo(startColor-color, ringSize))
	}
	return count*ringSize - farthestBack
}

func day02(s *scanner.Scanner[int], score func(iter.Seq[int]) int) (int, error) {
	return score(s.Values()), s.Err()
}

func day02p01(r io.Reader) (string, error) {
	distance, err := day02(newProgramScanner(r), programDistance)
	return strconv.Itoa(distance), err
}

func day02p02(r io.Reader) (string, error) {
	distance, err := day02(newProgramScanner(r), bestRearrangedDistance)
	return strconv.Itoa(distance), err
}
