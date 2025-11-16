package main

import (
	"strconv"
	"strings"
)

func Ex012(low, high int) string {
	ans := []string{}
	for i := low; i <= high; i++ {
		temp := strconv.FormatInt(int64(i), 10)
		a, b, c := temp[0], temp[1], temp[2]
		if a%2 == 0 && b%2 == 0 && c%2 == 0 {
			ans = append(ans, temp)
		}
	}
	return strings.Join(ans, ",")
}
