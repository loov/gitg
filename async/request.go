package async

import (
	"context"
	"iter"
	"sync"

	"gioui.org/app"
)

// Request manages cancellable background work. When a new request is made,
// any previous in-flight work is cancelled and its result discarded.
type Request[Out any] struct {
	w *app.Window

	mu      sync.Mutex
	cancel  context.CancelFunc
	seq     uint64
	result  Out
	err     error
	changed bool
	loading bool
}

// NewRequest creates a Request that invalidates w when results arrive.
func NewRequest[Out any](w *app.Window) *Request[Out] {
	return &Request[Out]{w: w}
}

// Do cancels any previous in-flight work and starts fn in a new goroutine.
// The function receives a context that is cancelled when a newer request
// supersedes this one. Stale results are discarded.
func (r *Request[Out]) Do(fn func(context.Context) (Out, error)) {
	r.mu.Lock()
	if r.cancel != nil {
		r.cancel()
	}
	r.seq++
	seq := r.seq
	r.loading = true
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.mu.Unlock()

	go func() {
		out, err := fn(ctx)

		r.mu.Lock()
		defer r.mu.Unlock()

		if r.seq != seq {
			return // stale
		}
		r.loading = false
		r.result = out
		r.err = err
		r.changed = true
		r.w.Invalidate()
	}()
}

// Changes returns an iterator that yields 0 or 1 results.
// If a result has arrived since the last call, it yields the result and error.
func (r *Request[Out]) Changes() iter.Seq2[Out, error] {
	return func(yield func(Out, error) bool) {
		r.mu.Lock()
		if !r.changed {
			r.mu.Unlock()
			return
		}
		val, err := r.result, r.err
		r.changed = false
		r.mu.Unlock()
		yield(val, err)
	}
}

// Loading reports whether a request is currently in flight.
func (r *Request[Out]) Loading() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loading
}
