package aoc2026

import (
	"bufio"
	"io"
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

func day02p01(r io.Reader) (string, error) {
	s := newProgramScanner(r)
	var total int
	at := startColor
	for next := range s.Values() {
		total += travelDistance(at, next)
		at = next
	}
	return strconv.Itoa(total), s.Err()
}

func day02p02(r io.Reader) (string, error) {
	s := newProgramScanner(r)
	var count, farthestBack int
	for color := range s.Values() {
		count++
		farthestBack = max(farthestBack, xmath.Modulo(startColor-color, ringSize))
	}
	return strconv.Itoa(count*ringSize - farthestBack), s.Err()
}
