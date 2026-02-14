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
	seen    map[any]struct{}
	pending bool
	loaded  bool
}

// NewRequest creates a Request that invalidates w when results arrive.
func NewRequest[Out any](w *app.Window) *Request[Out] {
	return &Request[Out]{w: w}
}

// Go cancels any previous in-flight work and starts fn in a new goroutine.
// The function receives a context that is cancelled when a newer request
// supersedes this one. Stale results are discarded.
func (r *Request[Out]) Go(fn func(context.Context) (Out, error)) {
	r.mu.Lock()
	if r.cancel != nil {
		r.cancel()
	}
	r.seq++
	seq := r.seq
	r.pending = true
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.mu.Unlock()
	r.w.Invalidate()

	go func() {
		out, err := fn(ctx)

		r.mu.Lock()
		defer r.mu.Unlock()

		if r.seq != seq {
			return // stale
		}
		r.pending = false
		r.loaded = true
		r.result = out
		r.err = err
		clear(r.seen)
		r.w.Invalidate()
	}()
}

// Activity reports the current state of the request.
func (r *Request[Out]) Activity() Activity {
	r.mu.Lock()
	defer r.mu.Unlock()
	var a Activity
	if r.pending {
		a |= Pending
	}
	if r.loaded {
		a |= Loaded
	}
	return a
}

// Changes returns an iterator that yields the current result if tag
// has not yet seen it. Multiple listeners can use different tags to
// independently track changes.
func (r *Request[Out]) Changes(tag any) iter.Seq2[Out, error] {
	return func(yield func(Out, error) bool) {
		r.mu.Lock()
		if !r.loaded {
			r.mu.Unlock()
			return
		}
		if _, ok := r.seen[tag]; ok {
			r.mu.Unlock()
			return
		}
		if r.seen == nil {
			r.seen = map[any]struct{}{}
		}
		r.seen[tag] = struct{}{}
		val, err := r.result, r.err
		r.mu.Unlock()
		yield(val, err)
	}
}
