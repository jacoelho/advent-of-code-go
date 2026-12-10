package search

import (
	"iter"
	"math"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
)

// BFSWithVisited marks nodes when queued, using the caller's visited set. The
// start is always yielded, even if already visited. Stopping skips expansion of
// the last yielded node but leaves queued nodes marked in visited.
func BFSWithVisited[T comparable](start T, visited collections.Set[T], neighbours func(T) iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		visited.Add(start)
		frontier := collections.NewDeque[T](10)
		frontier.PushBack(start)
		enqueue := func(node T) bool {
			if !visited.Contains(node) {
				visited.Add(node)
				frontier.PushBack(node)
			}
			return true
		}

		for frontier.Size() > 0 {
			node, _ := frontier.PopFront()
			if !yield(node) {
				return
			}

			neighbours(node)(enqueue)
		}
	}
}

// BFS yields each node reachable from start once, in breadth-first order.
func BFS[T comparable](start T, neighbours func(T) iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		BFSWithVisited(start, collections.NewSet[T](), neighbours)(yield)
	}
}

// BFSTree visits every occurrence without deduplication, preserving child order
// within each depth. It yields a node before expanding it; stopping iteration
// skips expansion. An empty slice makes a leaf.
//
// Child values are copied into the frontier; their referenced data remains owned
// by the caller. Each iteration has a fresh frontier, but replay also requires a
// repeatable callback. The caller must ensure finiteness or enforce search limits.
func BFSTree[T any](start T, children func(T) []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		frontier := collections.NewDeque[T](32)
		frontier.PushBack(start)
		for frontier.Size() > 0 {
			node, _ := frontier.PopFront()
			if !yield(node) {
				return
			}
			for _, child := range children(node) {
				frontier.PushBack(child)
			}
		}
	}
}

// BFSDistanceTo returns the number of edges on a shortest path from start to
// target, or -1 if target is unreachable.
func BFSDistanceTo[T comparable](start, target T, neighbours func(T) iter.Seq[T]) int {
	if start == target {
		return 0
	}
	distance := -1
	bfsDistances([]T{start}, math.MaxInt, neighbours, func(node T, depth int) bool {
		if node != target {
			return true
		}
		distance = depth
		return false
	})
	return distance
}

// BFSMaxDistance returns the greatest shortest-path distance from start to any
// reachable node.
func BFSMaxDistance[T comparable](start T, neighbours func(T) iter.Seq[T]) int {
	maxDist := 0
	bfsDistances([]T{start}, math.MaxInt, neighbours, func(_ T, depth int) bool {
		maxDist = depth
		return true
	})
	return maxDist
}

// BFSDistances returns the shortest-path distance from start to every reachable
// node, including start at distance zero.
func BFSDistances[T comparable](start T, neighbours func(T) iter.Seq[T]) map[T]int {
	return bfsDistances([]T{start}, math.MaxInt, neighbours, nil)
}

// BFSDistancesFrom returns the shortest-path distance from the nearest of
// starts to every reachable node, including each start at distance zero.
func BFSDistancesFrom[T comparable](starts []T, neighbours func(T) iter.Seq[T]) map[T]int {
	return bfsDistances(starts, math.MaxInt, neighbours, nil)
}

// BFSDistancesWithin returns the shortest-path distance from start to every
// node at most maxDistance edges away, including start at distance zero. Nodes
// at maxDistance are not expanded, so neighbours is never called for them.
func BFSDistancesWithin[T comparable](start T, maxDistance int, neighbours func(T) iter.Seq[T]) map[T]int {
	return bfsDistances([]T{start}, maxDistance, neighbours, nil)
}

func bfsDistances[T comparable](starts []T, maxDistance int, neighbours func(T) iter.Seq[T], visit func(T, int) bool) map[T]int {
	distances := make(map[T]int, len(starts))
	frontier := collections.NewDeque[T](max(10, len(starts)))
	for _, start := range starts {
		if _, seen := distances[start]; !seen {
			distances[start] = 0
			frontier.PushBack(start)
		}
	}
	var depth int
	enqueue := func(neighbour T) bool {
		if _, seen := distances[neighbour]; !seen {
			distances[neighbour] = depth + 1
			frontier.PushBack(neighbour)
		}
		return true
	}
	for frontier.Size() > 0 {
		node, _ := frontier.PopFront()
		depth = distances[node]
		if visit != nil && !visit(node, depth) {
			break
		}
		if depth < maxDistance {
			neighbours(node)(enqueue)
		}
	}
	return distances
}
