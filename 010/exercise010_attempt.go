package main

import (
	"sort"
	"strings"
)

func Ex010(input string) string {
	res := []string{}
	seenMap := map[string]bool{}
	words := strings.Split(input, " ")
	for _, word := range words {
		if _, exists := seenMap[word]; !exists {
			seenMap[word] = true
			res = append(res, word)
		}
	}
	sort.Strings(res)
	return strings.Join(res, " ")
}
