package async

import (
	"iter"
	"sync"

	"gioui.org/app"
)

// Value is a concurrency-safe value that wakes the Gio event loop
// when updated from a background goroutine.
type Value[T any] struct {
	w       *app.Window
	mu      sync.Mutex
	value   T
	seen    map[any]struct{}
	pending int
	loaded  bool
}

// NewValue creates a Value that invalidates w on updates.
func NewValue[T any](w *app.Window) *Value[T] {
	return &Value[T]{w: w}
}

// Set stores val and wakes the event loop.
func (v *Value[T]) Set(val T) {
	v.mu.Lock()
	v.value = val
	v.loaded = true
	clear(v.seen)
	v.mu.Unlock()
	v.w.Invalidate()
}

// Go runs fn in a new goroutine and stores the result.
func (v *Value[T]) Go(fn func() T) {
	v.mu.Lock()
	v.pending++
	v.mu.Unlock()
	v.w.Invalidate()

	go func() {
		val := fn()
		v.mu.Lock()
		v.value = val
		v.loaded = true
		v.pending--
		clear(v.seen)
		v.mu.Unlock()
		v.w.Invalidate()
	}()
}

// Activity reports the current state of the value.
func (v *Value[T]) Activity() Activity {
	v.mu.Lock()
	defer v.mu.Unlock()
	var a Activity
	if v.pending > 0 {
		a |= Pending
	}
	if v.loaded {
		a |= Loaded
	}
	return a
}

// Changes returns an iterator that yields the current value if tag
// has not yet seen it. Multiple listeners can use different tags to
// independently track changes.
func (v *Value[T]) Changes(tag any) iter.Seq[T] {
	return func(yield func(T) bool) {
		v.mu.Lock()
		if !v.loaded {
			v.mu.Unlock()
			return
		}
		if _, ok := v.seen[tag]; ok {
			v.mu.Unlock()
			return
		}
		if v.seen == nil {
			v.seen = map[any]struct{}{}
		}
		v.seen[tag] = struct{}{}
		val := v.value
		v.mu.Unlock()
		yield(val)
	}
}
