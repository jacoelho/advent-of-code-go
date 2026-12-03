package aoc2026

import (
	"io"
	"strconv"

	"github.com/jacoelho/advent-of-code-go/pkg/grid"
)

const (
	ground = '.'
	tree   = '#'
)

func treePositions(g grid.Bytes) []grid.Position2D[int] {
	var trees []grid.Position2D[int]
	for i, cell := range g.Cells() {
		if cell == tree {
			trees = append(trees, g.Position(i))
		}
	}
	return trees
}

func treeAt(g grid.Bytes, p grid.Position2D[int]) bool {
	return g.Contains(p) && g.At(p) == tree
}

func closesSquare(g grid.Bytes, from, to grid.Position2D[int]) bool {
	side := to.Sub(from).TurnRight()
	return treeAt(g, from.Add(side)) && treeAt(g, to.Add(side))
}

func squares(g grid.Bytes, aligned bool) int {
	trees := treePositions(g)
	var count int
	for i, from := range trees {
		for _, to := range trees[i+1:] {
			if aligned && to.Y != from.Y {
				break
			}
			if to.X > from.X && closesSquare(g, from, to) {
				count++
			}
		}
	}
	return count
}

func day03(r io.Reader, aligned bool) (string, error) {
	g, err := grid.ReadBytes(r, []byte{ground, tree})
	return strconv.Itoa(squares(g, aligned)), err
}

func day03p01(r io.Reader) (string, error) {
	return day03(r, true)
}

func day03p02(r io.Reader) (string, error) {
	return day03(r, false)
}
