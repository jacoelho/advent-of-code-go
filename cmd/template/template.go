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
	flag.TextVar(&year, "year", year, "which `YEAR`")
	flag.TextVar(&day, "day", day, "which `DAY`")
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

func run(p puzzle) (err error) {
	internal, err := os.OpenRoot("internal")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, internal.Close()) }()
	dir := fmt.Sprintf("aoc%d", p.Year)
	if err := internal.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	base := filepath.Join(dir, "day"+p.PaddedDay())
	for path, tmpl := range map[string]*template.Template{
		base + ".go":      dayTmpl,
		base + "_test.go": testTmpl,
	} {
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, p); err != nil {
			return err
		}
		src, err := format.Source(buf.Bytes())
		if err != nil {
			return err
		}
		f, err := internal.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, err = f.Write(src)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}
