package main

import "math"

func Ex006(input []int) []int {
	ans := make([]int, len(input))

	for i, v := range input {
		ans[i] = int(math.Sqrt(float64((100 * v) / 30)))
	}
	return ans
}
