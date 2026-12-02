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

func backDistance(from, to int) int {
	return xmath.Modulo(from-to, ringSize)
}

func travelDistance(from, to int) int {
	return ringSize - backDistance(from, to)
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

func programMaxDistance(program iter.Seq[int]) int {
	var count, farthestBack int
	for color := range program {
		count++
		farthestBack = max(farthestBack, backDistance(startColor, color))
	}
	return count*ringSize - farthestBack
}

func day02(r io.Reader, score func(iter.Seq[int]) int) (string, error) {
	s := newProgramScanner(r)
	return strconv.Itoa(score(s.Values())), s.Err()
}

func day02p01(r io.Reader) (string, error) {
	return day02(r, programDistance)
}

func day02p02(r io.Reader) (string, error) {
	return day02(r, programMaxDistance)
}
