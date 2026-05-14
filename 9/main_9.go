package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func cube(a float64) float64 {
	return a * a * a
}

func gen(ctx context.Context, limit, n int) <-chan uint8 {
	out := make(chan uint8)

	go func() {
		defer close(out)
		for range limit {
			select {
			case <-ctx.Done():
				return
			case out <- uint8(rand.IntN(n)): //nolint:gosec // n ограничен uint8, переполнения нет
			}
		}
	}()

	return out
}

func transform[In, Out any](ctx context.Context, in <-chan In, fn func(In) Out) <-chan Out {
	out := make(chan Out)

	go func() {
		defer close(out)
		for v := range in {
			select {
			case <-ctx.Done():
				return
			case out <- fn(v):
			}
		}
	}()

	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const limit, n = 5, 255

	input := gen(ctx, limit, n)
	output := transform(ctx, input, func(v uint8) float64 {
		return cube(float64(v))
	})

	for i := range limit {
		v := <-output
		fmt.Printf("число %d: %.0f\n", i+1, v)
	}
}
