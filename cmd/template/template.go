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
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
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

func day{{ .PaddedDay }}p01(r io.Reader) (string, error) {
	return "", nil
}

func day{{ .PaddedDay }}p02(r io.Reader) (string, error) {
	return "", nil
}
`))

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
	var p puzzle
	flag.IntVar(&p.Year, "year", now.Year(), "which year")
	flag.IntVar(&p.Day, "day", now.Day(), "which day")
	flag.Parse()

	if err := run(p); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(p puzzle) error {
	if p.Year < 2015 {
		return fmt.Errorf("year %d: Advent of Code starts in 2015", p.Year)
	}
	if p.Day < 1 || p.Day > 25 {
		return fmt.Errorf("day %d: must be between 1 and 25", p.Day)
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

	for _, f := range files {
		if _, err := os.Stat(f.path); err == nil {
			return fmt.Errorf("file already exists: %s", f.path)
		}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	for _, f := range files {
		if err := writeNew(f.path, f.src); err != nil {
			return err
		}
	}
	return nil
}

func writeNew(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := f.Write(content); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}
