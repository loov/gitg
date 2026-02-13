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
	changed bool
}

// NewValue creates a Value that invalidates w on updates.
func NewValue[T any](w *app.Window) *Value[T] {
	return &Value[T]{w: w}
}

// Set stores val and wakes the event loop.
func (v *Value[T]) Set(val T) {
	v.mu.Lock()
	v.value = val
	v.changed = true
	v.mu.Unlock()
	v.w.Invalidate()
}

// Do runs fn in a new goroutine and stores the result.
func (v *Value[T]) Do(fn func() T) {
	go func() {
		v.Set(fn())
	}()
}

// Changes returns an iterator that yields 0 or 1 values.
// If the value has been updated since the last call, it yields the new value.
func (v *Value[T]) Changes() iter.Seq[T] {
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
