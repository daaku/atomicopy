// Package atomicopy
package atomicopy

import (
	"sync/atomic"

	"github.com/mohae/deepcopy"
)

// Read returns the current stored data, without making any copies.
// Use this if you're sure you wont be mutating it.
func Read[T any](p *atomic.Pointer[T]) T {
	t := p.Load()
	if t == nil {
		var newT T
		return newT
	}
	return *t
}

// Copy returns a deep copy of the currently stored data.
func Copy[T any](p *atomic.Pointer[T]) T {
	t := p.Load()
	if t == nil {
		var newT T
		return newT
	}
	return deepcopy.Copy(*t).(T)
}

// Mutate applies an idempotent mutation function to T. It can safely modify
// the copy of T it is given, and return it. The mutation function may be called
// more than once if the original data was modified concurrently.
func Mutate[T any](p *atomic.Pointer[T], f func(T) T) T {
	for {
		var tCopy T
		t := p.Load()
		if t != nil {
			tCopy = deepcopy.Copy(*t).(T)
		}
		tCopy = f(tCopy)
		if p.CompareAndSwap(t, &tCopy) {
			return tCopy
		}
	}
}
