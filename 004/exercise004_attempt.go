package main

import (
	"strconv"
	"strings"
)

func Ex004(input string) []int {
	stringSlice := strings.Split(input, ",")
	intSlice := make([]int, len(stringSlice))
	for i, v := range stringSlice {
		s := strings.Trim(v, " ")
		ss, _ := strconv.Atoi(s)
		intSlice[i] = ss
	}
	return intSlice
}
