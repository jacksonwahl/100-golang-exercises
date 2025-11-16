package main

import "errors"

func Ex002(num int) (uint64, error) {
	var sum uint64 = 1

	if num < 0 {
		return 0, errors.New("invalid number, its negative")
	}
	for i := num; i > 0; i-- {
		sum *= uint64(i)
	}
	return sum, nil
}
