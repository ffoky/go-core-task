package main

import (
	"fmt"
	"math/rand"
)

func sliceExample(slice []int) []int {
	result := make([]int, 0)
	for _, v := range slice {
		if v%2 == 0 {
			result = append(result, v)
		}
	}
	return result
}

func addElements(slice []int, num int) []int {
	result := make([]int, len(slice)+1)
	copy(result, slice)
	result[len(slice)] = num
	return result
}

func copySlice(slice []int) []int {
	result := make([]int, len(slice))
	copy(result, slice)
	return result
}

func removeElement(slice []int, index int) []int {
	result := make([]int, 0, len(slice)-1)
	result = append(result, slice[:index]...)
	result = append(result, slice[index+1:]...)
	return result
}

func main() {
	const size, maxVal, addVal, removeIdx = 10, 100, 42, 2

	originalSlice := make([]int, size)
	for i := range originalSlice {
		originalSlice[i] = rand.Intn(maxVal)
	}
	fmt.Println("orig", originalSlice)

	evens := sliceExample(originalSlice)
	fmt.Println("Только чётные:", evens)

	withNew := addElements(originalSlice, addVal)
	fmt.Println("c 42 в конце:", withNew)

	copied := copySlice(originalSlice)
	originalSlice[0] = 999
	fmt.Println("Оригинал после изменения:", originalSlice)
	fmt.Println("Копия:", copied)

	removed := removeElement(copied, removeIdx)
	fmt.Println("Удаление:", removed)
}
