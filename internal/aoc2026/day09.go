package aoc2026

import (
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
)

type direction uint8

const (
	up direction = iota
	right
	down
	left
)

var offsets = [...]grid.Position2D[int]{
	up:    {X: 0, Y: -1},
	right: {X: 1, Y: 0},
	down:  {X: 0, Y: 1},
	left:  {X: -1, Y: 0},
}

func (d direction) opposite() direction {
	return (d + 2) % 4
}

func (d direction) from(p grid.Position2D[int]) grid.Position2D[int] {
	return p.Add(offsets[d])
}

type traceShape struct {
	glyph byte
	cost  int
	ends  [2]direction
}

func (s traceShape) printTime(p grid.Position2D[int]) int {
	return s.cost * (1 + p.Y + 1000*p.X)
}

var traceShapes = [...]traceShape{
	{glyph: '|', cost: 2, ends: [2]direction{up, down}},
	{glyph: '-', cost: 3, ends: [2]direction{left, right}},
	{glyph: 'F', cost: 5, ends: [2]direction{down, right}},
	{glyph: '7', cost: 7, ends: [2]direction{down, left}},
	{glyph: 'L', cost: 11, ends: [2]direction{up, right}},
	{glyph: 'J', cost: 13, ends: [2]direction{up, left}},
}

func shapeOfGlyph(glyph byte) traceShape {
	for _, shape := range traceShapes {
		if shape.glyph == glyph {
			return shape
		}
	}
	panic("unknown trace " + string(glyph))
}

type side uint8

const (
	disconnected side = iota
	undecided
	connected
)

type sides [len(offsets)]side

func (s sides) count(state side) int {
	n := 0
	for _, x := range s {
		if x == state {
			n++
		}
	}
	return n
}

func (s sides) shape() (traceShape, bool) {
	for _, shape := range traceShapes {
		if s[shape.ends[0]] == connected && s[shape.ends[1]] == connected {
			return shape, true
		}
	}
	return traceShape{}, false
}

type cell int

type connectionRule func(r *repair, i cell)

func degreeRule(r *repair, i cell) {
	s := r.sides[i]
	switch c, u := s.count(connected), s.count(undecided); {
	case c == 2:
		r.decideRemaining(i, disconnected)
	case c+u == 2:
		r.decideRemaining(i, connected)
	}
}

func earlyLoopRule(r *repair, i cell) {
	if r.sides[i].count(connected) != 1 || r.paths == 1 {
		return
	}
	for d := range direction(len(offsets)) {
		if r.sides[i][d] == undecided && r.neighbour(i, d) == r.otherEnd[i] {
			r.decide(i, d, disconnected)
		}
	}
}

func singleLoopRule(r *repair, i cell) {
	degreeRule(r, i)
	earlyLoopRule(r, i)
}

type repair struct {
	board    grid.Bytes
	steps    [len(offsets)]cell
	paths    int
	sides    []sides
	otherEnd []cell
	queued   []bool
	queue    *collections.Deque[cell]
}

func newRepair(board grid.Bytes) *repair {
	n := len(board.Cells())
	r := &repair{
		board:    board,
		steps:    [...]cell{up: cell(-board.Width()), right: 1, down: cell(board.Width()), left: -1},
		sides:    make([]sides, n),
		otherEnd: make([]cell, n),
		queued:   make([]bool, n),
		queue:    collections.NewDeque[cell](n),
	}
	for i, glyph := range board.Cells() {
		p := board.Position(i)
		r.otherEnd[i] = cell(i)
		if glyph == '#' {
			continue
		}
		r.paths++
		for d := range direction(len(offsets)) {
			if q := d.from(p); board.Contains(q) && board.At(q) != '#' {
				r.sides[i][d] = undecided
			}
		}
	}
	for i, glyph := range board.Cells() {
		c := cell(i)
		r.enqueue(c)
		if glyph == '#' || glyph == '.' {
			continue
		}
		for _, d := range shapeOfGlyph(glyph).ends {
			r.decide(c, d, connected)
		}
		r.decideRemaining(c, disconnected)
	}
	return r
}

func (r *repair) neighbour(i cell, d direction) cell {
	return i + r.steps[d]
}

func (r *repair) enqueue(i cell) {
	if !r.queued[i] {
		r.queued[i] = true
		r.queue.PushBack(i)
	}
}

func (r *repair) decide(i cell, d direction, state side) {
	if r.sides[i][d] != undecided {
		return
	}
	j := r.neighbour(i, d)
	r.sides[i][d] = state
	r.sides[j][d.opposite()] = state
	r.enqueue(i)
	r.enqueue(j)
	if state == connected {
		r.join(i, j)
	}
}

func (r *repair) decideRemaining(i cell, state side) {
	for d := range direction(len(offsets)) {
		r.decide(i, d, state)
	}
}

func (r *repair) join(i, j cell) {
	a, z := r.otherEnd[i], r.otherEnd[j]
	if a == j {
		return
	}
	r.otherEnd[a], r.otherEnd[z] = z, a
	r.paths--
	r.enqueue(a)
	r.enqueue(z)
}

func (r *repair) deduce(rule connectionRule) {
	for i, ok := r.queue.PopFront(); ok; i, ok = r.queue.PopFront() {
		r.queued[i] = false
		rule(r, i)
	}
}

func (r *repair) printTime() int {
	total := 0
	for i, s := range r.sides {
		if shape, ok := s.shape(); ok {
			total += shape.printTime(r.board.Position(i))
		}
	}
	return total
}

func mainboardPrintTime(rd io.Reader, rule connectionRule) (string, error) {
	board, err := grid.ReadBytes(rd, "#.|-F7LJ")
	if err != nil {
		return "", err
	}
	r := newRepair(board)
	r.deduce(rule)
	return strconv.Itoa(r.printTime()), nil
}

func day09p01(r io.Reader) (string, error) {
	return mainboardPrintTime(r, degreeRule)
}

func day09p02(r io.Reader) (string, error) {
	return mainboardPrintTime(r, singleLoopRule)
}
