package main

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func makeChan(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestFanInMergesAllValues(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	merged := FanIn(ctx, makeChan(1, 2), makeChan(3, 4), makeChan(5, 6))

	got := make([]int, 0, 6)
	for v := range merged {
		got = append(got, v)
	}
	sort.Ints(got)
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6}, got)
}

func TestFanInSingleChannel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	merged := FanIn(ctx, makeChan(42))
	assert.Equal(t, 42, <-merged)
}

func TestFanInStopsOnCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())

	ch := make(chan int)
	merged := FanIn(ctx, ch)

	cancel()
	close(ch)

	_, ok := <-merged
	assert.False(t, ok)
}
