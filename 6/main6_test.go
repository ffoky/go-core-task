package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeneratorProducesValues(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := generator(ctx)
	v1 := <-ch
	v2 := <-ch
	v3 := <-ch
	assert.NotNil(t, v1)
	assert.NotNil(t, v2)
	assert.NotNil(t, v3)
}

func TestGeneratorClosesChannel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	count := 0
	for range generator(ctx) {
		count++
	}
	assert.Equal(t, limit, count)
}

func TestGeneratorIsRandom(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := generator(ctx)
	seen := make(map[int]bool)
	for v := range ch {
		seen[v] = true
	}
	assert.Greater(t, len(seen), 1)
}
