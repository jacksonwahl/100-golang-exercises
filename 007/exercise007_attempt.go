package main

func Ex007(x, y int) [][]int {
	arr := make([][]int, x)
	for i := 0; i < x; i++ {
		for j := 0; j < y; j++ {
			arr[i] = append(arr[i], i*j)
		}
	}
	return arr
}
