package aoc2022

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jacoelho/advent-of-code-go/pkg/convert"
	"github.com/jacoelho/advent-of-code-go/pkg/xiter"
	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

type terminalDirectory struct {
	parent   int
	children map[string]int
	files    map[string]int64
	size     int64
}

type terminalSession struct {
	directories []terminalDirectory
	current     int
	listing     bool
}

func newTerminalDirectory(parent int) terminalDirectory {
	return terminalDirectory{parent: parent, children: make(map[string]int), files: make(map[string]int64)}
}

func directorySizes(r io.Reader) ([]int64, error) {
	input, err := puzzleInput(r)
	if err != nil {
		return nil, err
	}
	session := terminalSession{directories: []terminalDirectory{newTerminalDirectory(-1)}}
	for line := range strings.SplitSeq(input, "\n") {
		if err := session.apply(line); err != nil {
			return nil, err
		}
	}
	return session.totalSizes()
}

func (t *terminalSession) apply(line string) error {
	if line == "$ ls" {
		t.listing = true
		return nil
	}
	if name, ok := strings.CutPrefix(line, "$ cd "); ok {
		t.listing = false
		return t.cd(name)
	}
	if !t.listing {
		return fmt.Errorf("listing outside ls")
	}
	if name, ok := strings.CutPrefix(line, "dir "); ok {
		_, err := t.child(name)
		return err
	}
	return t.addFile(line)
}

func (t *terminalSession) cd(name string) error {
	switch name {
	case "/":
		t.current = 0
	case "..":
		if t.directories[t.current].parent < 0 {
			return fmt.Errorf("cd above root")
		}
		t.current = t.directories[t.current].parent
	default:
		next, err := t.child(name)
		if err != nil {
			return err
		}
		t.current = next
	}
	return nil
}

func (t *terminalSession) child(name string) (int, error) {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return 0, fmt.Errorf("invalid directory name")
	}
	if _, ok := t.directories[t.current].files[name]; ok {
		return 0, fmt.Errorf("file/directory conflict")
	}
	if index, ok := t.directories[t.current].children[name]; ok {
		return index, nil
	}
	index := len(t.directories)
	t.directories[t.current].children[name] = index
	t.directories = append(t.directories, newTerminalDirectory(t.current))
	return index, nil
}

func (t *terminalSession) addFile(line string) error {
	sizeText, name, ok := strings.Cut(line, " ")
	if !ok || name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return fmt.Errorf("invalid file listing")
	}
	size, err := convert.ScanNumber[int64]([]byte(sizeText))
	if err != nil {
		return err
	}
	if size < 0 {
		return fmt.Errorf("negative file size")
	}
	dir := &t.directories[t.current]
	if _, ok := dir.children[name]; ok {
		return fmt.Errorf("file/directory conflict")
	}
	if previous, ok := dir.files[name]; ok {
		if previous != size {
			return fmt.Errorf("conflicting file sizes")
		}
		return nil
	}
	total, ok := xmath.CheckedAdd(dir.size, size)
	if !ok {
		return fmt.Errorf("directory size overflows")
	}
	dir.size = total
	dir.files[name] = size
	return nil
}

func (t *terminalSession) totalSizes() ([]int64, error) {
	sizes := make([]int64, len(t.directories))
	for i := len(t.directories) - 1; i >= 0; i-- {
		size := t.directories[i].size
		sizes[i] = size
		if parent := t.directories[i].parent; parent >= 0 {
			total, ok := xmath.CheckedAdd(t.directories[parent].size, size)
			if !ok {
				return nil, fmt.Errorf("directory size overflows")
			}
			t.directories[parent].size = total
		}
	}
	return sizes, nil
}

func day07p01(r io.Reader) (string, error) {
	sizes, err := directorySizes(r)
	if err != nil {
		return "", err
	}
	small := xiter.FromSlice(sizes).Filter(func(size int64) bool { return size <= 100_000 })
	total := xiter.Sum(small.All())
	return strconv.FormatInt(total, 10), nil
}

func day07p02(r io.Reader) (string, error) {
	sizes, err := directorySizes(r)
	if err != nil {
		return "", err
	}
	required := sizes[0] - 40_000_000
	if required <= 0 {
		return "0", nil
	}
	best := sizes[0]
	for _, size := range sizes {
		if size >= required {
			best = min(best, size)
		}
	}
	return strconv.FormatInt(best, 10), nil
}
