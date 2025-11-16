package main

import (
	"fmt"
	"unicode"
)

func Ex013(input string) string {
	letterCount, digitCount := 0, 0
	for _, char := range input {
		if unicode.IsLetter(char) {
			letterCount += 1
		} else if unicode.IsDigit(char) {
			digitCount += 1
		}
	}

	return fmt.Sprintf("LETTERS %v, DIGITS %v", letterCount, digitCount)
}
