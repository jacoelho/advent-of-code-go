// Package search provides graph traversals, shortest-path searches, and binary
// search over monotone predicates.
package search

import (
	"fmt"
	"math"
	"slices"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
)

// Edges emits a state's outgoing edges and their costs. It must stop when yield
// returns false and must not retain yield or call it concurrently. An error
// aborts the search, including any partial expansion.
// State identity, terminal states, and finite graph generation belong to callers.
type Edges[T comparable] func(T, func(T, int) bool) error

// Limits bounds search storage and expansion. Zero means unlimited; negative
// limits are invalid. MaxStates bounds distinct discovered states, including
// start. MaxFrontier bounds queued entries, including stale entries.
// MaxExpanded bounds non-goal, non-stale entries whose edges are requested,
// including reopenings.
type Limits struct {
	MaxExpanded int
	MaxStates   int
	MaxFrontier int
}

// AStarDistance finds the minimum cost to a terminal goal without storing paths.
// Edge costs must be nonnegative. A nil heuristic means zero (Dijkstra); otherwise
// it must be nonnegative, admissible, and zero at goals. Improved states reopen,
// so consistency is not required. Validation applies to encountered edges and
// estimates. A failed search returns (0, false, nil); errors return no result.
func AStarDistance[T comparable](start T, goal func(T) bool, edges Edges[T], heuristic func(T) int, limits Limits) (int, bool, error) {
	result, err := weightedSearch(start, goal, edges, heuristic, limits, distanceOnly)
	return result.cost, result.found, err
}

// AStar has the same contract as AStarDistance and also returns one optimal path,
// including start and goal. Ties between optimal paths are unspecified.
func AStar[T comparable](start T, goal func(T) bool, edges Edges[T], heuristic func(T) int, limits Limits) (int, []T, bool, error) {
	result, err := weightedSearch(start, goal, edges, heuristic, limits, onePath)
	if err != nil || !result.found {
		return 0, nil, false, err
	}
	path := []T{result.goals[0]}
	for path[len(path)-1] != start {
		path = append(path, result.previous[path[len(path)-1]])
	}
	slices.Reverse(path)
	return result.cost, path, true, nil
}

// DijkstraOptimalStates returns the union of states on all minimum-cost routes
// to any terminal goal, in unspecified order. Costs must be strictly positive:
// predecessors then form a DAG, avoiding ambiguous zero-cost detours. It stores
// predecessor edges, never complete paths. Failure and limits follow AStarDistance.
func DijkstraOptimalStates[T comparable](start T, goal func(T) bool, edges Edges[T], limits Limits) (int, []T, bool, error) {
	result, err := weightedSearch(start, goal, edges, nil, limits, optimalStates)
	if err != nil || !result.found {
		return 0, nil, false, err
	}
	seen := collections.NewSet[T]()
	pending := result.goals
	var states []T
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen.Contains(current) {
			continue
		}
		seen.Add(current)
		states = append(states, current)
		pending = append(pending, result.parents[current]...)
	}
	return result.cost, states, true, nil
}

type retention uint8

const (
	distanceOnly retention = iota
	onePath
	optimalStates
)

type weightedEntry[T comparable] struct {
	state T
	cost  int
}

type weightedResult[T comparable] struct {
	cost     int
	found    bool
	goals    []T
	previous map[T]T
	parents  map[T][]T
}

func weightedSearch[T comparable](
	start T, goal func(T) bool, edges Edges[T], heuristic func(T) int, limits Limits, keep retention,
) (weightedResult[T], error) {
	fail := func(err error) (weightedResult[T], error) { return weightedResult[T]{}, err }
	if limits.MaxExpanded < 0 || limits.MaxStates < 0 || limits.MaxFrontier < 0 {
		return fail(fmt.Errorf("search limits must be nonnegative"))
	}
	score, err := estimate(heuristic, start)
	if err != nil {
		return fail(err)
	}
	s := &weightedRun[T]{
		heuristic: heuristic,
		limits:    limits,
		keep:      keep,
		distances: map[T]int{start: 0},
		result:    newWeightedResult[T](keep),
	}
	s.frontier.Push(score, weightedEntry[T]{state: start})
	relax := s.relax
	expanded := 0
	for s.frontier.Len() > 0 {
		s.current, s.currentScore, _ = s.frontier.Pop()
		if s.current.cost != s.distances[s.current.state] {
			continue
		}
		if s.result.found && s.current.cost > s.result.cost {
			break // Only the Dijkstra all-optimal-states search continues past a goal.
		}
		if goal(s.current.state) {
			s.result.cost, s.result.found = s.current.cost, true
			if keep != distanceOnly {
				s.result.goals = append(s.result.goals, s.current.state)
			}
			if keep != optimalStates {
				return s.result, nil
			}
			continue
		}
		if limits.MaxExpanded > 0 && expanded == limits.MaxExpanded {
			return fail(fmt.Errorf("search exceeds %d expanded states", limits.MaxExpanded))
		}
		expanded++
		s.edgeErr = nil
		if err := edges(s.current.state, relax); err != nil {
			return fail(err)
		}
		if s.edgeErr != nil {
			return fail(s.edgeErr)
		}
	}
	return s.result, nil
}

func newWeightedResult[T comparable](keep retention) weightedResult[T] {
	var result weightedResult[T]
	switch keep {
	case distanceOnly:
	case onePath:
		result.previous = make(map[T]T)
	case optimalStates:
		result.parents = make(map[T][]T)
	}
	return result
}

func estimate[T any](heuristic func(T) int, state T) (int, error) {
	if heuristic == nil {
		return 0, nil
	}
	value := heuristic(state)
	if value < 0 {
		return 0, fmt.Errorf("search heuristic must be nonnegative")
	}
	return value, nil
}

type weightedRun[T comparable] struct {
	heuristic    func(T) int
	limits       Limits
	keep         retention
	frontier     collections.RadixHeap[weightedEntry[T]]
	distances    map[T]int
	result       weightedResult[T]
	current      weightedEntry[T]
	currentScore int
	edgeErr      error
}

func (s *weightedRun[T]) relax(next T, cost int) bool {
	if s.edgeErr == nil {
		s.edgeErr = s.relaxEdge(next, cost)
	}
	return s.edgeErr == nil
}

func (s *weightedRun[T]) relaxEdge(next T, cost int) error {
	if cost < 0 || s.keep == optimalStates && cost == 0 {
		return fmt.Errorf("invalid search edge cost %d", cost)
	}
	if s.current.cost > math.MaxInt-cost {
		return fmt.Errorf("search path cost overflows int")
	}
	distance := s.current.cost + cost
	previous, exists := s.distances[next]
	if exists && distance >= previous {
		if s.keep == optimalStates && distance == previous {
			s.result.parents[next] = append(s.result.parents[next], s.current.state)
		}
		return nil
	}
	remaining, err := estimate(s.heuristic, next)
	if err != nil {
		return err
	}
	if distance > math.MaxInt-remaining {
		return fmt.Errorf("search priority overflows int")
	}
	if !exists && s.limits.MaxStates > 0 && len(s.distances) == s.limits.MaxStates {
		return fmt.Errorf("search exceeds %d discovered states", s.limits.MaxStates)
	}
	if s.limits.MaxFrontier > 0 && s.frontier.Len() == s.limits.MaxFrontier {
		return fmt.Errorf("search exceeds %d queued entries", s.limits.MaxFrontier)
	}
	s.distances[next] = distance
	// Pathmax keeps scores from dropping below the current one, as the radix
	// heap requires; it preserves admissibility for inconsistent heuristics.
	s.frontier.Push(max(distance+remaining, s.currentScore), weightedEntry[T]{state: next, cost: distance})
	switch s.keep {
	case distanceOnly:
	case onePath:
		s.result.previous[next] = s.current.state
	case optimalStates:
		s.result.parents[next] = []T{s.current.state}
	}
	return nil
}
