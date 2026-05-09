package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		slice1   []string
		slice2   []string
		expected []string
	}{
		{
			name:     "из примера",
			slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:   []string{"banana", "date", "fig"},
			expected: []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			name:     "нет пересечений",
			slice1:   []string{"a", "b"},
			slice2:   []string{"c", "d"},
			expected: []string{"a", "b"},
		},
		{
			name:     "полное совпадение",
			slice1:   []string{"a", "b"},
			slice2:   []string{"a", "b"},
			expected: []string{},
		},
		{
			name:     "первый пустой",
			slice1:   []string{},
			slice2:   []string{"a"},
			expected: []string{},
		},
		{
			name:     "второй пустой",
			slice1:   []string{"a", "b"},
			slice2:   []string{},
			expected: []string{"a", "b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, diff(tt.slice1, tt.slice2))
		})
	}
}
