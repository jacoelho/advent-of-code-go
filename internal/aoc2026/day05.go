package aoc2026

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"iter"
	"math"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
	"github.com/jacoelho/advent-of-code-go/pkg/search"
)

type microwaveDisplay int

const maxMicrowaveDisplay microwaveDisplay = 9999

type microwaveButton func(microwaveDisplay) microwaveDisplay

func (d microwaveDisplay) appendDigits(digits microwaveDisplay) microwaveDisplay {
	shift := microwaveDisplay(10)
	for digits >= shift {
		shift *= 10
	}
	return d*shift + digits
}

func (d microwaveDisplay) backspace() microwaveDisplay {
	return d / 10
}

func (d microwaveDisplay) octal() microwaveDisplay {
	var octal microwaveDisplay
	for place, rest := microwaveDisplay(1), d; rest > 0; place, rest = place*10, rest/8 {
		octal += rest % 8 * place
	}
	return octal
}

func (d microwaveDisplay) replaceDigit(from, to microwaveDisplay) microwaveDisplay {
	var replaced microwaveDisplay
	for place, rest := microwaveDisplay(1), d; ; place *= 10 {
		digit := rest % 10
		if digit == from {
			digit = to
		}
		replaced += digit * place
		if rest /= 10; rest == 0 {
			return replaced
		}
	}
}

func parseMicrowaveButton(label []byte) (microwaveButton, error) {
	text := label[1 : len(label)-1]
	switch {
	case string(text) == "oct":
		return microwaveDisplay.octal, nil
	case string(text) == "bksp":
		return microwaveDisplay.backspace, nil
	case text[0] == '*':
		factor, err := convert.ScanNumber[microwaveDisplay](text[1:])
		return func(d microwaveDisplay) microwaveDisplay { return d * factor }, err
	case text[0] == '/':
		divisor, err := convert.ScanNumber[microwaveDisplay](text[1:])
		return func(d microwaveDisplay) microwaveDisplay { return d / divisor }, err
	case bytes.HasPrefix(text[1:], []byte("->")):
		from, fromErr := convert.ScanNumber[microwaveDisplay](text[:1])
		to, toErr := convert.ScanNumber[microwaveDisplay](text[3:])
		return func(d microwaveDisplay) microwaveDisplay { return d.replaceDigit(from, to) }, errors.Join(fromErr, toErr)
	default:
		digits, err := convert.ScanNumber[microwaveDisplay](text)
		return func(d microwaveDisplay) microwaveDisplay { return d.appendDigits(digits) }, err
	}
}

type microwave []microwaveButton

func (m microwave) displaysAfterOnePress(display microwaveDisplay) iter.Seq[microwaveDisplay] {
	return func(yield func(microwaveDisplay) bool) {
		for _, press := range m {
			if reached := press(display); reached <= maxMicrowaveDisplay && !yield(reached) {
				return
			}
		}
	}
}

func sumReachableMicrowaveDisplays(r io.Reader, presses int) (string, error) {
	s := scanner.NewScannerWithSplit(r, bufio.ScanWords, parseMicrowaveButton)
	var m microwave
	for button := range s.Values() {
		m = append(m, button)
	}
	var total int
	for display := range search.BFSDistancesWithin(0, presses, m.displaysAfterOnePress) {
		total += int(display)
	}
	return strconv.Itoa(total), s.Err()
}

func day05p01(r io.Reader) (string, error) {
	return sumReachableMicrowaveDisplays(r, 3)
}

func day05p02(r io.Reader) (string, error) {
	return sumReachableMicrowaveDisplays(r, math.MaxInt)
}
