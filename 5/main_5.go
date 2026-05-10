package main

import "fmt"

func intersect(a, b []int) (bool, []int) {
	m := make(map[int]struct{})
	flag := false
	res := make([]int, 0)
	for _, v := range a {
		m[v] = struct{}{}
	}

	for _, v := range b {
		if _, ok := m[v]; ok {
			res = append(res, v)
			flag = true
		}
	}
	return flag, res
}

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}
	fmt.Println("Слайс A:", a)
	fmt.Println("Слайс B:", b)
	found, common := intersect(a, b)
	fmt.Println("Есть пересечения?", found)
	fmt.Println("Общие элементы:", common)
}
