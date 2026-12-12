package search

import (
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

func indexedNeighbours(graph [][]int) func(int, func(int)) {
	return func(state int, yield func(int)) {
		for _, next := range graph[state] {
			yield(next)
		}
	}
}

func collectBFSIndexed(t *testing.T, visited []bool, starts []int, graph [][]int) map[int]int {
	t.Helper()
	got := make(map[int]int)
	previous := 0
	for state, distance := range BFSIndexed(visited, starts, indexedNeighbours(graph)) {
		if _, seen := got[state]; seen {
			t.Fatalf("state %d yielded twice", state)
		}
		if distance < previous {
			t.Fatalf("state %d at distance %d yielded after distance %d", state, distance, previous)
		}
		got[state], previous = distance, distance
	}
	return got
}

func TestBFSIndexedDistances(t *testing.T) {
	graph := [][]int{0: {1, 2}, 1: {3}, 2: {3}, 3: {4}, 4: {}, 5: {0}}
	got := collectBFSIndexed(t, make([]bool, 6), []int{0}, graph)
	want := map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 4: 3}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBFSIndexedMultipleStarts(t *testing.T) {
	graph := [][]int{0: {1}, 1: {2}, 2: {3}, 3: {}, 4: {3}}
	got := collectBFSIndexed(t, make([]bool, 5), []int{0, 0, 4}, graph)
	want := map[int]int{0: 0, 1: 1, 2: 2, 3: 1, 4: 0}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBFSIndexedSharedVisitedSkipsEarlierSearches(t *testing.T) {
	graph := [][]int{0: {1}, 1: {0}, 2: {3}, 3: {2, 1}}
	visited := make([]bool, 4)
	first := collectBFSIndexed(t, visited, []int{0}, graph)
	second := collectBFSIndexed(t, visited, []int{3}, graph)
	third := collectBFSIndexed(t, visited, []int{1}, graph)
	if want := map[int]int{0: 0, 1: 1}; !maps.Equal(first, want) {
		t.Errorf("first search: got %v, want %v", first, want)
	}
	if want := map[int]int{3: 0, 2: 1}; !maps.Equal(second, want) {
		t.Errorf("second search: got %v, want %v", second, want)
	}
	if len(third) != 0 {
		t.Errorf("search from a visited state yielded %v", third)
	}
}

func TestBFSIndexedStopsWhenIterationStops(t *testing.T) {
	expanded := 0
	for range BFSIndexed(make([]bool, 1), []int{0}, func(int, func(int)) { expanded++ }) {
		break
	}
	if expanded != 0 {
		t.Fatalf("neighbours called %d times after the iteration stopped", expanded)
	}
}

func TestBFSIndexedMatchesBFSDistances(t *testing.T) {
	const seed, n = 12, 40
	random := rand.New(rand.NewPCG(seed, seed))
	for round := range 50 {
		graph := make([][]int, n)
		for from := range graph {
			for range random.IntN(3) {
				graph[from] = append(graph[from], random.IntN(n))
			}
		}
		got := collectBFSIndexed(t, make([]bool, n), []int{0}, graph)
		want := BFSDistances(0, func(s int) iter.Seq[int] { return slices.Values(graph[s]) })
		if !maps.Equal(got, want) {
			t.Fatalf("seed %d round %d: got %v, BFSDistances %v", seed, round, got, want)
		}
	}
}
