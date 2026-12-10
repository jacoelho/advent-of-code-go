// Input-fetch downloads a puzzle input to inputs/YEAR/DD.txt, using the
// session cookie in AOC_SESSION_COOKIE. An existing file is left unchanged.
//
// Usage:
//
//	input-fetch [-year YEAR] [-day DAY]
//
// Year and day default to today's date.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"
)

const (
	envSessionCookie = "AOC_SESSION_COOKIE"
	defaultTimeout   = time.Second * 30
)

func main() {
	var year, day int
	flag.IntVar(&year, "year", time.Now().Year(), "which year")
	flag.IntVar(&day, "day", time.Now().Day(), "which day")
	flag.Parse()

	if err := fetch(year, day); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func fetch(year, day int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	return run(ctx, year, day)
}

func run(ctx context.Context, year, day int) (err error) {
	sessionCookie := os.Getenv(envSessionCookie)
	if sessionCookie == "" {
		return fmt.Errorf("error: %s environment variable not set", envSessionCookie)
	}

	if err := os.MkdirAll("inputs", 0o750); err != nil {
		return fmt.Errorf("error creating inputs directory: %w", err)
	}
	inputs, err := os.OpenRoot("inputs")
	if err != nil {
		return fmt.Errorf("error opening inputs directory: %w", err)
	}
	defer func() { err = errors.Join(err, inputs.Close()) }()

	yearDir := strconv.Itoa(year)
	outputPath := filepath.Join(yearDir, fmt.Sprintf("%02d.txt", day))

	if _, err := inputs.Stat(outputPath); err == nil {
		fmt.Fprintf(os.Stderr, "file already exists: %s\n", filepath.Join("inputs", outputPath))
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("error checking file: %w", err)
	}

	if err := inputs.MkdirAll(yearDir, 0o750); err != nil {
		return fmt.Errorf("error creating directory: %w", err)
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Cookie", "session="+sessionCookie)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error downloading input: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("error: received status %s", resp.Status)
	}

	file, err := inputs.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	if _, err := io.Copy(file, resp.Body); err != nil {
		return errors.Join(fmt.Errorf("error writing file: %w", err), file.Close())
	}

	return file.Close()
}
