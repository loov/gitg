package main

import (
	"context"
	"iter"
	"sync"

	"gioui.org/app"
)

// AsyncRequest manages cancellable background work. When a new request is made,
// any previous in-flight work is cancelled and its result discarded.
type AsyncRequest[In, Out any] struct {
	w  *app.Window
	fn func(context.Context, In) (Out, error)

	mu      sync.Mutex
	cancel  context.CancelFunc
	seq     uint64
	result  Out
	changed bool
	loading bool
}

// NewAsyncRequest creates an AsyncRequest that runs fn for each request
// and invalidates w when results arrive.
func NewAsyncRequest[In, Out any](w *app.Window, fn func(context.Context, In) (Out, error)) *AsyncRequest[In, Out] {
	return &AsyncRequest[In, Out]{w: w, fn: fn}
}

// Request cancels any previous in-flight work and starts fn(ctx, input) in a
// new goroutine. Stale results (from a superseded request) are discarded.
func (r *AsyncRequest[In, Out]) Request(input In) {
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
		out, err := r.fn(ctx, input)

		r.mu.Lock()
		defer r.mu.Unlock()

		if r.seq != seq {
			return // stale
		}
		r.loading = false
		if err != nil {
			return
		}
		r.result = out
		r.changed = true
		r.w.Invalidate()
	}()
}

// Changes returns an iterator that yields 0 or 1 results.
// If a result has arrived since the last call, it yields that result.
func (r *AsyncRequest[In, Out]) Changes() iter.Seq[Out] {
	return func(yield func(Out) bool) {
		r.mu.Lock()
		if !r.changed {
			r.mu.Unlock()
			return
		}
		val := r.result
		r.changed = false
		r.mu.Unlock()
		yield(val)
	}
}

// Loading reports whether a request is currently in flight.
func (r *AsyncRequest[In, Out]) Loading() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loading
}
