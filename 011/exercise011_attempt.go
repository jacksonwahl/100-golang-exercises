package main

import (
	"errors"
	"strconv"
	"strings"
)

func Ex011(input string) (string, error) {
	nums := strings.Split(input, ",")
	ans := []string{}
	for _, num := range nums {
		dec, err := strconv.ParseInt(num, 2, 64)
		if err != nil {
			return "", errors.New("cant parse to int")
		}
		if dec%5 == 0 {
			ans = append(ans, num)
		}
	}
	return strings.Join(ans, ","), nil
}
