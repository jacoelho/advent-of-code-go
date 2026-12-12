package search

import (
	"fmt"
	"iter"
	"math"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
)

// DijkstraIndexed yields each state reachable from starts once, with its
// shortest distance, in nondecreasing distance order; ties are unspecified.
// States are integers in [0, n). edges emits the outgoing edges of a state and
// must not retain yield; it is called for a state only after that state has
// been yielded. Edge costs must be nonnegative: a negative cost panics.
// Stopping the iteration stops the search, and each iteration runs a new one.
func DijkstraIndexed(n int, starts []int, edges func(state int, yield func(next, cost int))) iter.Seq2[int, int] {
	type entry struct{ state, distance int }
	return func(yield func(int, int) bool) {
		distances := make([]int, n)
		for i := range distances {
			distances[i] = math.MaxInt
		}
		frontier := collections.NewHeap(func(a, b entry) bool { return a.distance < b.distance })
		for _, s := range starts {
			if distances[s] != 0 {
				distances[s] = 0
				frontier.Push(entry{s, 0})
			}
		}
		var current int
		relax := func(next, cost int) {
			if cost < 0 {
				panic(fmt.Sprintf("search: negative edge cost %d", cost))
			}
			if d := current + cost; d < distances[next] {
				distances[next] = d
				frontier.Push(entry{next, d})
			}
		}
		for e := range frontier.PopSeq() {
			if e.distance != distances[e.state] {
				continue
			}
			if !yield(e.state, e.distance) {
				return
			}
			current = e.distance
			edges(e.state, relax)
		}
	}
}
