package search

import (
	"math/rand/v2"
	"testing"
)

type indexedEdge struct{ to, cost int }

func indexedEdges(graph [][]indexedEdge) func(int, func(int, int)) {
	return func(state int, yield func(int, int)) {
		for _, e := range graph[state] {
			yield(e.to, e.cost)
		}
	}
}

func collectIndexed(t *testing.T, n int, starts []int, graph [][]indexedEdge) map[int]int {
	t.Helper()
	got := make(map[int]int)
	previous := 0
	for state, distance := range DijkstraIndexed(n, starts, indexedEdges(graph)) {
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

func TestDijkstraIndexedShortestDistances(t *testing.T) {
	graph := [][]indexedEdge{
		0: {{1, 10}, {2, 1}},
		1: {{3, 100}},
		2: {{1, 1}},
		3: {},
		4: {{0, 1}},
	}
	got := collectIndexed(t, 5, []int{0}, graph)
	want := map[int]int{0: 0, 1: 2, 2: 1, 3: 102}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for state, distance := range want {
		if got[state] != distance {
			t.Errorf("state %d: got %d, want %d", state, got[state], distance)
		}
	}
}

func TestDijkstraIndexedMultipleStarts(t *testing.T) {
	graph := [][]indexedEdge{
		0: {{1, 5}},
		1: {{2, 5}},
		2: {},
		3: {{2, 2}},
	}
	got := collectIndexed(t, 4, []int{0, 0, 3}, graph)
	want := map[int]int{0: 0, 1: 5, 2: 2, 3: 0}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for state, distance := range want {
		if got[state] != distance {
			t.Errorf("state %d: got %d, want %d", state, got[state], distance)
		}
	}
}

func TestDijkstraIndexedStopsWhenIterationStops(t *testing.T) {
	expanded := 0
	edges := func(int, func(int, int)) { expanded++ }
	for range DijkstraIndexed(1, []int{0}, edges) {
		break
	}
	if expanded != 0 {
		t.Fatalf("edges called %d times after the iteration stopped", expanded)
	}
}

func TestDijkstraIndexedNegativeCostPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("negative edge cost did not panic")
		}
	}()
	for range DijkstraIndexed(2, []int{0}, indexedEdges([][]indexedEdge{{{1, -1}}, {}})) {
	}
}

func TestDijkstraIndexedMatchesAStarDistance(t *testing.T) {
	const seed, n = 12, 40
	random := rand.New(rand.NewPCG(seed, seed))
	for round := range 50 {
		graph := make([][]indexedEdge, n)
		for from := range graph {
			for range random.IntN(4) {
				graph[from] = append(graph[from], indexedEdge{random.IntN(n), random.IntN(10)})
			}
		}
		got := collectIndexed(t, n, []int{0}, graph)
		edges := func(from int, yield func(int, int) bool) error {
			for _, e := range graph[from] {
				if !yield(e.to, e.cost) {
					break
				}
			}
			return nil
		}
		for goal := range n {
			want, found, err := AStarDistance(0, func(s int) bool { return s == goal }, edges, nil, Limits{})
			if err != nil {
				t.Fatal(err)
			}
			distance, reached := got[goal]
			if found != reached || found && want != distance {
				t.Fatalf("seed %d round %d goal %d: got (%d, %t), AStarDistance (%d, %t)", seed, round, goal, distance, reached, want, found)
			}
		}
	}
}
