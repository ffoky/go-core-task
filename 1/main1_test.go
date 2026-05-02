package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetTypeName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"целое число", 42, "int"},
		{"дробное", 3.14, "float64"},
		{"строка", "hello", "string"},
		{"булево", true, "bool"},
		{"комплексное", complex64(1 + 2i), "complex64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, getTypeName(tt.input))
		})
	}
}

func TestConvertToString(t *testing.T) {
	t.Parallel()
	result := convertToString(1, 2, 3, 0.5, "X", false, 0)
	assert.Equal(t, "1230.5Xfalse(0+0i)", result)
}

func TestStringtoRuneSlice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		expected []rune
	}{
		{"латиница", "abc", []rune{'a', 'b', 'c'}},
		{"пустая строка", "", []rune{}},
		{"кириллица", "Привет", []rune("Привет")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, StringtoRuneSlice(tt.input))
		})
	}
}

func TestHashWithSalt(t *testing.T) {
	t.Parallel()
	hash := hashWithSalt([]rune("abcdef"), "go-2024")
	assert.Len(t, hash, 64)
	assert.Equal(t, hash, hashWithSalt([]rune("abcdef"), "go-2024"))
}

func TestHashWithSaltDiffers(t *testing.T) {
	t.Parallel()
	assert.NotEqual(t, hashWithSalt([]rune("hello"), "go-2024"), hashWithSalt([]rune("hello"), ""))
}

func TestHashWithSaltPlacement(t *testing.T) {
	t.Parallel()
	assert.Equal(t, hashWithSalt([]rune("aXb"), ""), hashWithSalt([]rune("ab"), "X"))
}
