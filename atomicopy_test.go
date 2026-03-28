package atomicopy

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/daaku/ensure"
)

func TestStart(t *testing.T) {
	count := runtime.NumCPU() * 2
	var wg sync.WaitGroup
	wg.Add(count)
	emptySlice := new(atomic.Pointer[[]int])
	for range count {
		go func() {
			defer wg.Done()
			c := Copy(emptySlice)
			ensure.DeepEqual(t, len(c), 0)
		}()
	}
	wg.Wait()
}
