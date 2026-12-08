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

// letter returns the letter at position i. Step n appends its block at offset
// n(n-1)/2 past the seed, so the step holding offset i is the largest n with
// n² - n - 2i <= 0, the floor of the quadratic root (1 + √(1 + 8i)) / 2.
func letter(seed string, i int) byte {
	for i >= len(seed) {
		i -= len(seed)
		n := (1 + xmath.Sqrt(1+8*i)) / 2
		i = 2*n - 2 - (i - n*(n-1)/2)
	}
	return seed[i]
}

func passPassword(r io.Reader, securityProtocol int) (string, error) {
	spec, err := readPasswordSpec(r)
	if err != nil {
		return "", err
	}
	password := make([]byte, spec.length)
	for k := range password {
		password[k] = letter(spec.seed, securityProtocol+spec.start-1+k)
	}
	return string(password), nil
}

func day08p01(r io.Reader) (string, error) {
	return passPassword(r, 0)
}

func day08p02(r io.Reader) (string, error) {
	return passPassword(r, 100000000000000)
}
