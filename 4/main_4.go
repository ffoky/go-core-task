package main

import "fmt"

func diff(slice1, slice2 []string) []string {
	res := make([]string, 0)
	m := make(map[string]struct{})
	for _, v := range slice2 {
		m[v] = struct{}{}
	}

	for _, v := range slice1 {
		if _, ok := m[v]; !ok {
			res = append(res, v)
		}
	}
	return res
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	fmt.Println("слайс 1:", slice1)
	fmt.Println("слайс 2:", slice2)
	fmt.Println("Есть в первом, нет во втором:", diff(slice1, slice2))
}
