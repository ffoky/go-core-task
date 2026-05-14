package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCube(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"из примера", 3, 27},
		{"единица", 1, 1},
		{"большое", 5, 125},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.InEpsilon(t, tt.expected, cube(tt.input), 1e-10)
		})
	}
}

func TestCubeZero(t *testing.T) {
	t.Parallel()
	assert.InDelta(t, 0.0, cube(0), 1e-10)
}

func TestGenProducesValuesInRange(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const n = 100
	for v := range gen(ctx, 20, n) {
		assert.Less(t, v, uint8(n))
	}
}

func TestGenProducesExactlyLimitValues(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const limit, n = 10, 200
	count := 0
	for range gen(ctx, limit, n) {
		count++
	}
	assert.Equal(t, limit, count)
}

func TestGenStopsEarlyOnCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())

	const limit, n = 100, 50
	ch := gen(ctx, limit, n)
	<-ch
	cancel()

	count := 1
	for range ch {
		count++
	}
	assert.LessOrEqual(t, count, limit)
}

func TestTransform(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    []uint8
		expected []float64
	}{
		{"из примера", []uint8{1, 2, 3}, []float64{1, 8, 27}},
		{"нули и единицы", []uint8{0, 1}, []float64{0, 1}},
		{"большое число", []uint8{5}, []float64{125}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			in := make(chan uint8, len(tt.input))
			for _, v := range tt.input {
				in <- v
			}
			close(in)

			out := transform(ctx, in, func(v uint8) float64 {
				return cube(float64(v))
			})

			got := make([]float64, 0, len(tt.input))
			for v := range out {
				got = append(got, v)
			}
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestPipeline(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan uint8, 3)
	in <- 2
	in <- 3
	in <- 4
	close(in)

	out := transform(ctx, in, func(v uint8) float64 { return cube(float64(v)) })
	assert.InEpsilon(t, 8.0, <-out, 1e-10)
	assert.InEpsilon(t, 27.0, <-out, 1e-10)
	assert.InEpsilon(t, 64.0, <-out, 1e-10)
}
