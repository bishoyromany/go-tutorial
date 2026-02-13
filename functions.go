package main

import (
	"errors"
	"fmt"
)

func printText(val string) {
	fmt.Println(val)
}

func multiply(a, b int) int {
	return a * b
}

func device(a, b int) (int, error) {
	var err error
	if b == 0 {
		err = errors.New("division by zero is not allowed")
		return 0, err
	}
	return a / b, nil
}
