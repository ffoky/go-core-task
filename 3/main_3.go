package main

import (
	"fmt"
	"maps"
)

type StringIntMap struct {
	data map[string]int
}

func NewStringIntMap() *StringIntMap {
	return &StringIntMap{data: make(map[string]int)}
}

func (m *StringIntMap) Add(key string, value int) {
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	delete(m.data, key)
}

func (m *StringIntMap) Copy() map[string]int {
	newMap := maps.Clone(m.data)
	return newMap
}

func (m *StringIntMap) Exists(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *StringIntMap) Get(key string) (int, bool) {
	v, ok := m.data[key]
	return v, ok
}

func main() {
	m := NewStringIntMap()

	m.Add("apple", 1)
	m.Add("banana", 2) //nolint:mnd // демонстрационные значения
	m.Add("cherry", 3) //nolint:mnd // демонстрационные значения
	fmt.Println("Добавили три элемента:", m.data)

	m.Remove("banana")
	fmt.Println("Без banana:", m.data)

	fmt.Println("apple есть?", m.Exists("apple"))
	fmt.Println("banana есть?", m.Exists("banana"))

	v, ok := m.Get("apple")
	fmt.Printf("Получили apple: v=%d, нашли=%v\n", v, ok)

	copied := m.Copy()
	copied["apple"] = 999
	fmt.Println("Копия после изменения:", copied)
	fmt.Println("Оригинал:", m.data)
}
