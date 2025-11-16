package main

import (
	"strconv"
	"strings"
)

func Ex001Attempt(low, high int) string {
	var nums []string
	for i := low; i <= high; i++ {
		if i%7 == 0 && i%5 != 0 {
			nums = append(nums, strconv.Itoa(i))
		}
	}
	return strings.Join(nums, ",")
}
