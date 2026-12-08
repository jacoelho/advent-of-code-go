package aoc2026

import (
	"bytes"
	"io"
	"slices"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

type passwordSpec struct {
	seed   string
	start  int
	length int
}

func readPasswordSpec(r io.Reader) (passwordSpec, error) {
	s := scanner.NewScanner(r, func(line []byte) (string, error) {
		_, value, _ := bytes.Cut(line, []byte(": "))
		return string(value), nil
	})
	values := slices.Collect(s.Values())
	if err := s.Err(); err != nil {
		return passwordSpec{}, err
	}
	start, err := convert.ScanNumber[int]([]byte(values[1]))
	if err != nil {
		return passwordSpec{}, err
	}
	length, err := convert.ScanNumber[int]([]byte(values[2]))
	return passwordSpec{seed: values[0], start: start, length: length}, err
}

// extensionStep returns the step N whose appended block holds the letter at
// offset past the seed. Step N's block starts at offset (N-1)N/2, so N is the
// largest integer with N² - N - 2·offset <= 0, the floor of the quadratic root
// (1 + √(1 + 8·offset)) / 2. Taking the integer square root first gives the
// same floor.
func extensionStep(offset int) int {
	return (1 + xmath.Sqrt(1+8*offset)) / 2
}

func writeExtended(seed string, dst []byte, i int) {
	for len(dst) > 0 {
		if i < len(seed) {
			copied := copy(dst, seed[i:])
			dst, i = dst[copied:], i+copied
			continue
		}
		offset := i - len(seed)
		step := extensionStep(offset)
		inBlock := offset - (step-1)*step/2
		run := min(len(dst), step-inBlock)
		writeExtended(seed, dst[:run], 2*step-1-inBlock-run)
		slices.Reverse(dst[:run])
		dst, i = dst[run:], i+run
	}
}

func passPassword(r io.Reader, securityProtocol int) (string, error) {
	spec, err := readPasswordSpec(r)
	if err != nil {
		return "", err
	}
	password := make([]byte, spec.length)
	writeExtended(spec.seed, password, securityProtocol+spec.start-1)
	return string(password), nil
}

func day08p01(r io.Reader) (string, error) {
	return passPassword(r, 0)
}

func day08p02(r io.Reader) (string, error) {
	return passPassword(r, 100000000000000)
}
