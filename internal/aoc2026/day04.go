package aoc2026

import (
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

const illegible = '?'

func barcodes(r io.Reader) *scanner.Scanner[[]byte] {
	return scanner.NewScanner(r, func(line []byte) ([]byte, error) { return line, nil })
}

func printsBarcode(barcode []byte, period int) bool {
	for start := range period {
		var slotColor byte = illegible
		for i := start; i < len(barcode); i += period {
			switch color := barcode[i]; {
			case color == illegible: // ignore
			case slotColor == illegible:
				slotColor = color
			case color != slotColor:
				return false
			}
		}
	}
	return true
}

func fewestInstructions(barcode []byte) int {
	for period := 1; period < len(barcode); period++ {
		if printsBarcode(barcode, period) {
			return period
		}
	}
	return len(barcode)
}

func day04p01(r io.Reader) (string, error) {
	s := barcodes(r)
	var total int
	for barcode := range s.Values() {
		total += fewestInstructions(barcode)
	}
	return strconv.Itoa(total), s.Err()
}

func day04p02(r io.Reader) (string, error) {
	s := barcodes(r)
	var barcode []byte
	for line := range s.Values() {
		barcode = append(barcode, line...)
	}
	return strconv.Itoa(fewestInstructions(barcode)), s.Err()
}
