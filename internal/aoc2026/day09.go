package aoc2026

import (
	"io"
	"iter"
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

func directions() iter.Seq[direction] {
	return func(yield func(direction) bool) {
		for d := range direction(len(offsets)) {
			if !yield(d) {
				return
			}
		}
	}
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

type connectionRule func(r *repair, p grid.Position2D[int])

func degreeRule(r *repair, p grid.Position2D[int]) {
	s := r.sides[r.board.Index(p)]
	switch c, u := s.count(connected), s.count(undecided); {
	case c == 2:
		r.decideRemaining(p, disconnected)
	case c+u == 2:
		r.decideRemaining(p, connected)
	}
}

func earlyLoopRule(r *repair, p grid.Position2D[int]) {
	i := r.board.Index(p)
	if r.sides[i].count(connected) != 1 || r.paths == 1 {
		return
	}
	for d := range directions() {
		if d.from(p) == r.otherEnd[i] {
			r.decide(p, d, disconnected)
		}
	}
}

func singleLoopRule(r *repair, p grid.Position2D[int]) {
	degreeRule(r, p)
	earlyLoopRule(r, p)
}

type repair struct {
	board    grid.Bytes
	paths    int
	sides    []sides
	otherEnd []grid.Position2D[int]
	queued   []bool
	queue    *collections.Deque[grid.Position2D[int]]
}

func newRepair(board grid.Bytes) *repair {
	n := len(board.Cells())
	r := &repair{
		board:    board,
		sides:    make([]sides, n),
		otherEnd: make([]grid.Position2D[int], n),
		queued:   make([]bool, n),
		queue:    collections.NewDeque[grid.Position2D[int]](n),
	}
	for i, glyph := range board.Cells() {
		p := board.Position(i)
		r.otherEnd[i] = p
		if glyph == '#' {
			continue
		}
		r.paths++
		for d := range directions() {
			if q := d.from(p); board.Contains(q) && board.At(q) != '#' {
				r.sides[i][d] = undecided
			}
		}
	}
	for i, glyph := range board.Cells() {
		p := board.Position(i)
		r.enqueue(p)
		if glyph == '#' || glyph == '.' {
			continue
		}
		for _, d := range shapeOfGlyph(glyph).ends {
			r.decide(p, d, connected)
		}
		r.decideRemaining(p, disconnected)
	}
	return r
}

func (r *repair) enqueue(p grid.Position2D[int]) {
	if i := r.board.Index(p); !r.queued[i] {
		r.queued[i] = true
		r.queue.PushBack(p)
	}
}

func (r *repair) decide(p grid.Position2D[int], d direction, state side) {
	i := r.board.Index(p)
	if r.sides[i][d] != undecided {
		return
	}
	q := d.from(p)
	r.sides[i][d] = state
	r.sides[r.board.Index(q)][d.opposite()] = state
	r.enqueue(p)
	r.enqueue(q)
	if state == connected {
		r.join(p, q)
	}
}

func (r *repair) decideRemaining(p grid.Position2D[int], state side) {
	for d := range directions() {
		r.decide(p, d, state)
	}
}

func (r *repair) join(p, q grid.Position2D[int]) {
	a, z := r.otherEnd[r.board.Index(p)], r.otherEnd[r.board.Index(q)]
	if a == q {
		return
	}
	r.otherEnd[r.board.Index(a)], r.otherEnd[r.board.Index(z)] = z, a
	r.paths--
	r.enqueue(a)
	r.enqueue(z)
}

func (r *repair) deduce(rule connectionRule) {
	for p, ok := r.queue.PopFront(); ok; p, ok = r.queue.PopFront() {
		r.queued[r.board.Index(p)] = false
		rule(r, p)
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
