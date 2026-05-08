package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 1)
	v, ok := m.Get("foo")
	assert.True(t, ok)
	assert.Equal(t, 1, v)
}

func TestAddOverwrite(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 1)
	m.Add("foo", 42)
	v, _ := m.Get("foo")
	assert.Equal(t, 42, v)
}

func TestRemove(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 1)
	m.Remove("foo")
	assert.False(t, m.Exists("foo"))
}

func TestRemoveNonExistent(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Remove("нет такого")
}

func TestCopyIsIndependent(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 1)
	copied := m.Copy()
	copied["foo"] = 999
	v, _ := m.Get("foo")
	assert.Equal(t, 1, v)
}

func TestCopyContainsAllElements(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("a", 1)
	m.Add("b", 2)
	assert.Equal(t, map[string]int{"a": 1, "b": 2}, m.Copy())
}

func TestExists(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 1)
	assert.True(t, m.Exists("foo"))
	assert.False(t, m.Exists("bar"))
}

func TestGetFound(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	m.Add("foo", 7)
	v, ok := m.Get("foo")
	assert.True(t, ok)
	assert.Equal(t, 7, v)
}

func TestGetNotFound(t *testing.T) {
	t.Parallel()
	m := NewStringIntMap()
	_, ok := m.Get("нет такого")
	assert.False(t, ok)
}
