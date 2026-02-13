package main

import (
	"iter"
	"sync"

	"gioui.org/app"
)

// AsyncValue is a concurrency-safe value that wakes the Gio event loop
// when updated from a background goroutine.
type AsyncValue[T any] struct {
	w       *app.Window
	mu      sync.Mutex
	value   T
	changed bool
}

// NewAsyncValue creates an AsyncValue that invalidates w on updates.
func NewAsyncValue[T any](w *app.Window) *AsyncValue[T] {
	return &AsyncValue[T]{w: w}
}

// Set stores val and wakes the event loop.
func (v *AsyncValue[T]) Set(val T) {
	v.mu.Lock()
	v.value = val
	v.changed = true
	v.mu.Unlock()
	v.w.Invalidate()
}

// Changes returns an iterator that yields 0 or 1 values.
// If the value has been updated since the last call, it yields the new value.
func (v *AsyncValue[T]) Changes() iter.Seq[T] {
	return func(yield func(T) bool) {
		v.mu.Lock()
		if !v.changed {
			v.mu.Unlock()
			return
		}
		val := v.value
		v.changed = false
		v.mu.Unlock()
		yield(val)
	}
}
