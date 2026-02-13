package main

import (
	"fmt"
)

func main() {
	types()

	const name = "John Doe"

	age := 15

	if age < 18 {
		fmt.Printf("You are age is: %d.\n", age)
	}

	fmt.Println("Hello, World!")
}
