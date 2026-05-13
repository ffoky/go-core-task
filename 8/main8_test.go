package main

import (
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWaitGroupWaitsForAll(t *testing.T) {
	t.Parallel()
	wg := NewWaitGroup()
	var counter atomic.Int32

	wg.Add(5)
	for range 5 {
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}

	wg.Wait()
	assert.Equal(t, int32(5), counter.Load())
}

func TestWaitGroupSingleGoroutine(t *testing.T) {
	t.Parallel()
	wg := NewWaitGroup()
	done := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		close(done)
	}()

	wg.Wait()
	_, ok := <-done
	assert.False(t, ok)
}

func TestWaitGroupZero(t *testing.T) {
	t.Parallel()
	wg := NewWaitGroup()
	wg.Add(0)
	wg.Wait()
}

func TestDoneWithoutAddPanics(t *testing.T) {
	t.Parallel()
	wg := NewWaitGroup()
	assert.Panics(t, func() { wg.Done() })
}

func TestWaitWithoutAddPanics(t *testing.T) {
	t.Parallel()
	wg := NewWaitGroup()
	assert.Panics(t, func() { wg.Wait() })
}
