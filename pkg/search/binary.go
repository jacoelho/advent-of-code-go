package search

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

// BinarySearch finds the smallest value in [lo, hi] where predicate returns true.
// The predicate must be false below a threshold and true at or above it.
// An invalid interval is rejected before calling predicate. No match and predicate
// failures return errors; predicate errors remain available through errors.Is/As.
func BinarySearch[T constraints.Integer](lo, hi T, predicate func(T) (bool, error)) (T, error) {
	if lo > hi {
		return 0, fmt.Errorf("invalid search interval [%v, %v]", lo, hi)
	}
	match, err := predicate(hi)
	if err != nil {
		return 0, fmt.Errorf("search predicate at %v: %w", hi, err)
	}
	if !match {
		return 0, fmt.Errorf("no match in search interval [%v, %v]", lo, hi)
	}

	for lo < hi {
		// This floor average cannot overflow, even across the full signed range.
		mid := (lo & hi) + ((lo ^ hi) >> 1)
		match, err := predicate(mid)
		if err != nil {
			return 0, fmt.Errorf("search predicate at %v: %w", mid, err)
		}
		if match {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo, nil
}
