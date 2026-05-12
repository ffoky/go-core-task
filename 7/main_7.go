package main

import (
	"context"
	"fmt"
	"sync"
)

func FanIn[T any](ctx context.Context, chans ...<-chan T) <-chan T {
	out := make(chan T)

	var wg sync.WaitGroup

	for _, ch := range chans {
		wg.Go(func() {
			for v := range ch {
				select {
				case <-ctx.Done():
					return
				case out <- v:
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		for _, v := range []int{1, 2, 3} {
			ch1 <- v
		}
		close(ch1)
	}()
	go func() {
		for _, v := range []int{4, 5, 6} {
			ch2 <- v
		}
		close(ch2)
	}()
	go func() {
		for _, v := range []int{7, 8, 9} {
			ch3 <- v
		}
		close(ch3)
	}()

	merged := FanIn(ctx, ch1, ch2, ch3)
	for v := range merged {
		fmt.Println(v)
	}
}
