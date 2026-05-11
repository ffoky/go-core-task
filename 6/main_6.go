package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

const (
	limit = 5
	N     = 100
)

func generator(ctx context.Context) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for range limit {
			select {
			case out <- rand.IntN(N):
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := generator(ctx)
	for range limit {
		fmt.Println("случайное число:", <-ch)
	}
}
