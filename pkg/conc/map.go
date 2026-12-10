// Package conc provides parallel evaluation of functions.
package conc

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
)

// Map returns f applied to each element of in, in input order, and the
// errors f returned joined with errors.Join. It calls f on every element,
// even after a call fails, concurrently from up to GOMAXPROCS goroutines, so
// f must be safe for concurrent use.
func Map[In, Out any](f func(In) (Out, error), in []In) ([]Out, error) {
	res := make([]Out, len(in))
	errs := make([]error, len(in))
	var idx atomic.Int64

	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(in)) {
		wg.Go(func() {
			for {
				inIdx := int(idx.Add(1) - 1)
				if inIdx >= len(in) {
					return
				}

				res[inIdx], errs[inIdx] = f(in[inIdx])
			}
		})
	}
	wg.Wait()
	return res, errors.Join(errs...)
}
