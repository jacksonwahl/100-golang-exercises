package main

import "strings"

func Ex009(input []string) []string {
	output := make([]string, len(input))

	for i, str := range input {
		output[i] = strings.ToUpper(str)
	}
	return output
}
