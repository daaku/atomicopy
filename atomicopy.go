// Package atomicopy
package atomicopy

import (
	"sync/atomic"

	"github.com/mohae/deepcopy"
)

func Copy[T any](p *atomic.Pointer[T]) T {
	t := p.Load()
	if t == nil {
		var newT T
		return newT
	}
	return deepcopy.Copy(*t).(T)
}

func Mutate[T any](p *atomic.Pointer[T], f func(T) T) {
	for {
		var tCopy T
		t := p.Load()
		if t != nil {
			tCopy = deepcopy.Copy(*t).(T)
		}
		f(tCopy)
		if p.CompareAndSwap(t, &tCopy) {
			return
		}
	}
}
