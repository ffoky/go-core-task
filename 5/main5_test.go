package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIntersect(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		a          []int
		b          []int
		wantFound  bool
		wantCommon []int
	}{
		{
			name:       "из примера",
			a:          []int{65, 3, 58, 678, 64},
			b:          []int{64, 2, 3, 43},
			wantFound:  true,
			wantCommon: []int{3, 64},
		},
		{
			name:       "совсем разные слайсы",
			a:          []int{1, 2, 3},
			b:          []int{4, 5, 6},
			wantFound:  false,
			wantCommon: []int{},
		},
		{
			name:       "одинаковые слайсы",
			a:          []int{1, 2, 3},
			b:          []int{1, 2, 3},
			wantFound:  true,
			wantCommon: []int{1, 2, 3},
		},
		{
			name:       "два пустых",
			a:          []int{},
			b:          []int{},
			wantFound:  false,
			wantCommon: []int{},
		},
		{
			name:       "один слайс пустой",
			a:          []int{1, 2, 3},
			b:          []int{},
			wantFound:  false,
			wantCommon: []int{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			found, common := intersect(tt.a, tt.b)
			assert.Equal(t, tt.wantFound, found)
			assert.ElementsMatch(t, tt.wantCommon, common)
		})
	}
}
