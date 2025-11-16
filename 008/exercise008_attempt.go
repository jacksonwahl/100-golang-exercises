package main

import (
	"sort"
	"strings"
)

func Ex008(wordString string) string {
	words := strings.Split(wordString, ",")
	sort.Strings(words)
	return strings.Join(words, ",")
}
