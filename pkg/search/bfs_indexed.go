package search

import "iter"

// BFSIndexed yields each state reachable from starts that is not already
// visited, with its distance from the nearest start, in nondecreasing distance
// order. States are indices into visited. A state is marked visited when it is
// first reached, so passing one visited slice to several searches skips the
// states earlier searches reached. neighbours emits the neighbours of a state
// and must not retain yield; it is called for a state only after that state has
// been yielded. Stopping the iteration stops the search.
func BFSIndexed(visited []bool, starts []int, neighbours func(state int, yield func(next int))) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		var queue []int
		push := func(next int) {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
		for _, s := range starts {
			push(s)
		}
		distance, layer := 0, len(queue)
		for len(queue) > 0 {
			if layer == 0 {
				distance, layer = distance+1, len(queue)
			}
			state := queue[0]
			queue, layer = queue[1:], layer-1
			if !yield(state, distance) {
				return
			}
			neighbours(state, push)
		}
	}
}
