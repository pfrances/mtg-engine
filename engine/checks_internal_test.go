package engine

import (
	"errors"
	"sync"

	"mtg-engine/engine/internal/layers"
)

// errRecomputed is what [Checks.Report] is told when a read from a cache or a fast path differs from what is computed again: the layers' sentinel, which the mechanics' wrap too.
var errRecomputed = layers.ErrRecomputed

// reports records what the checks of a game tell, for a test to read.
type reports struct {
	mu   sync.Mutex
	errs []error
}

// add records the error; it is a [Checks.Report].
func (r *reports) add(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errs = append(r.errs, err)
}

// reset forgets the errors told, so that a test reads only what is told after.
func (r *reports) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errs = nil
}

// count returns how many of the errors told are the target.
func (r *reports) count(target error) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, err := range r.errs {
		if errors.Is(err, target) {
			n++
		}
	}
	return n
}

// all returns the errors told.
func (r *reports) all() []error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]error(nil), r.errs...)
}

// recomputed reports whether something was told, and all of it a read that differs from what is computed again ([errRecomputed]).
func (r *reports) recomputed() bool {
	n := r.count(errRecomputed)
	return n > 0 && n == len(r.all())
}
