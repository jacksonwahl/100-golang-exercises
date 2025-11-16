package main

func Ex003(num int) map[int]int {
	squaredMap := make(map[int]int)
	for i := 1; i <= num; i++ {
		squaredMap[i] = i * i
	}
	return squaredMap
}
