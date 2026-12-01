// Template creates empty solution and test files for one puzzle under
// internal/aocYEAR. It refuses to overwrite existing files.
//
// Usage:
//
//	template [-year YEAR] [-day DAY]
//
// Year and day default to today's date.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strconv"
	"text/template"
	"time"
)

type puzzle struct {
	Year int
	Day  int
}

func (p puzzle) PaddedDay() string {
	return fmt.Sprintf("%02d", p.Day)
}

func (puzzle) Parts() []string {
	return []string{"01", "02"}
}

var dayTmpl = template.Must(template.New("day").Parse(`package aoc{{ .Year }}

import "io"

{{ range $part := .Parts }}
func day{{ $.PaddedDay }}p{{ $part }}(r io.Reader) (string, error) {
	return "", nil
}
{{ end }}`))

var testTmpl = template.Must(template.New("test").Parse(`package aoc{{ .Year }}

import (
	"strings"
	"testing"

	"github.com/jacoelho/advent-of-code-go/internal/aoc"
)
{{ range $part := .Parts }}
func Test_day{{ $.PaddedDay }}p{{ $part }}(t *testing.T) {
	t.Skip("not implemented")
	tests := []aoc.TestInput{
		{
			Input: strings.NewReader(` + "``" + `),
			Want:  "",
		},
		{
			Input: aoc.FileInput(t, {{ $.Year }}, {{ $.Day }}),
			Want:  "",
		},
	}
	aoc.AOCTest(t, day{{ $.PaddedDay }}p{{ $part }}, tests)
}
{{ end }}`))

func main() {
	now := time.Now()
	year, day := decimal(now.Year()), decimal(now.Day())
	flag.TextVar(&year, "year", year, "which year")
	flag.TextVar(&day, "day", day, "which day")
	flag.Parse()

	if err := run(puzzle{Year: int(year), Day: int(day)}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// decimal is an int flag value parsed in base 10, unlike flag.IntVar, which
// reads a zero-padded day such as 08 as octal.
type decimal int

func (d decimal) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, int64(d), 10), nil
}

func (d *decimal) UnmarshalText(text []byte) error {
	v, err := strconv.Atoi(string(text))
	if err != nil {
		return err
	}
	*d = decimal(v)
	return nil
}

func lastDay(year int) int {
	if year >= 2025 {
		return 12
	}
	return 25
}

func run(p puzzle) (err error) {
	if p.Year < 2015 {
		return fmt.Errorf("year %d: Advent of Code starts in 2015", p.Year)
	}
	if last := lastDay(p.Year); p.Day < 1 || p.Day > last {
		return fmt.Errorf("day %d: %d has days 1 to %d", p.Day, p.Year, last)
	}

	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("run from the module root: %w", err)
	}

	dir := filepath.Join("internal", fmt.Sprintf("aoc%d", p.Year))
	base := filepath.Join(dir, "day"+p.PaddedDay())

	files := []struct {
		path string
		tmpl *template.Template
		src  []byte
	}{
		{path: base + ".go", tmpl: dayTmpl},
		{path: base + "_test.go", tmpl: testTmpl},
	}

	for i, f := range files {
		var buf bytes.Buffer
		if err := f.tmpl.Execute(&buf, p); err != nil {
			return fmt.Errorf("render %s: %w", f.path, err)
		}
		src, err := format.Source(buf.Bytes())
		if err != nil {
			return fmt.Errorf("format %s: %w", f.path, err)
		}
		files[i].src = src
	}

	_, statErr := os.Stat(dir)
	createdDir := errors.Is(statErr, os.ErrNotExist)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	var created []string
	defer func() {
		if err == nil {
			return
		}
		for _, path := range created {
			err = errors.Join(err, os.Remove(path))
		}
		if createdDir {
			err = errors.Join(err, os.Remove(dir))
		}
	}()
	for _, f := range files {
		out, err := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("create %s: %w", f.path, err)
		}
		created = append(created, f.path)
		_, err = out.Write(f.src)
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return fmt.Errorf("write %s: %w", f.path, err)
		}
	}
	return nil
}
