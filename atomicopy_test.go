package atomicopy

import (
	"sync/atomic"
	"testing"

	"github.com/daaku/ensure"
)

func BenchmarkStart(b *testing.B) {
	emptySlice := new(atomic.Pointer[[]int])
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c := Copy(emptySlice)
			ensure.DeepEqual(b, len(c), 0)
		}
	})
}
