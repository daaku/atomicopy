package atomicopy

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"testing"

	"github.com/daaku/ensure"
)

func BenchmarkRead(b *testing.B) {
	emptySlice := new(atomic.Pointer[[]int])
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c := Read(emptySlice)
			ensure.DeepEqual(b, len(c), 0)
		}
	})
}

func BenchmarkCopy(b *testing.B) {
	emptySlice := new(atomic.Pointer[[]int])
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c := Copy(emptySlice)
			ensure.DeepEqual(b, len(c), 0)
		}
	})
}

func BenchmarkMutate(b *testing.B) {
	emptySlice := new(atomic.Pointer[[]int])
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c := Mutate(emptySlice, func(c []int) []int {
				return []int{42}
			})
			ensure.DeepEqual(b, c, []int{42})
		}
	})
}

func BenchmarkMix(b *testing.B) {
	mutatePercents := []int{0, 25, 50, 75, 100}
	optionA := []int{1}
	optionB := []int{1, 2}

	pointer := new(atomic.Pointer[[]int])
	pointer.Store(&optionA)

	for _, mutateChance := range mutatePercents {
		b.Run(fmt.Sprint(mutateChance), func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					var c []int

					if rand.Intn(100) < mutateChance {
						c = Mutate(pointer, func(c []int) []int {
							switch len(c) {
							case len(optionA):
								return optionB
							case len(optionB):
								return optionA
							}
							panic("unexpected")
						})
					} else {
						c = Copy(pointer)
					}

					if l := len(c); l != len(optionA) && l != len(optionB) {
						b.Fatal("unexpected length", l)
					}
				}
			})
		})
	}
}
