package main

import (
	"fmt"
)

func main() {
	types()

	const name = "John Doe"

	printText(name)

	multipliedValue := multiply(5, 10)
	fmt.Printf("Multiplied Value: %d\n", multipliedValue)

	devValue, err := device(10, 2)
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
	} else {
		fmt.Printf("Divided Value: %d\n", devValue)
	}
}
