package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceExample(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"смешанные", []int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{"все нечётные", []int{1, 3, 5}, []int{}},
		{"все чётные", []int{2, 4, 6}, []int{2, 4, 6}},
		{"пустой", []int{}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, sliceExample(tt.input))
		})
	}
}

func TestAddElements(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    []int
		num      int
		expected []int
	}{
		{"добавить в конец", []int{1, 2, 3}, 4, []int{1, 2, 3, 4}},
		{"добавить в пустой", []int{}, 7, []int{7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, addElements(tt.input, tt.num))
		})
	}
}

func TestAddElementsDoesNotMutateOriginal(t *testing.T) {
	t.Parallel()
	original := []int{1, 2, 3}
	addElements(original, 99)
	assert.Equal(t, []int{1, 2, 3}, original)
}

func TestCopySlice(t *testing.T) {
	t.Parallel()
	original := []int{1, 2, 3, 4, 5}
	copied := copySlice(original)
	assert.Equal(t, original, copied)
	original[0] = 999
	assert.Equal(t, 1, copied[0])
}

func TestCopySliceEmpty(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []int{}, copySlice([]int{}))
}

func TestRemoveElement(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    []int
		index    int
		expected []int
	}{
		{"удалить первый", []int{1, 2, 3}, 0, []int{2, 3}},
		{"удалить последний", []int{1, 2, 3}, 2, []int{1, 2}},
		{"удалить из середины", []int{1, 2, 3, 4}, 1, []int{1, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, removeElement(tt.input, tt.index))
		})
	}
}

func TestRemoveElementDoesNotMutateOriginal(t *testing.T) {
	t.Parallel()
	original := []int{1, 2, 3}
	removeElement(original, 1)
	assert.Equal(t, []int{1, 2, 3}, original)
}
