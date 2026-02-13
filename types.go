package main

import (
	"fmt"
	"unicode/utf8"
)

func types() {
	const pi = 3.14159
	fmt.Printf("Pi: %.5f\n", pi)

	// string types
	var name string = "John Doe"
	fmt.Printf("Name: %s\n", name)

	// int types
	var age int = 30
	fmt.Printf("Age: %d\n", age)

	// float types
	var height float64 = 1.75
	fmt.Printf("Height: %.2f meters\n", height)

	// boolean types
	var isStudent bool = true
	fmt.Printf("Is Student: %t\n", isStudent)

	studentText := "Hello, I am a student."

	if isStudent {
		fmt.Println(studentText)
		fmt.Printf("Text Length: %d\n", utf8.RuneCountInString(studentText))
	}

	var floatAge = float64(age)
	fmt.Printf("Float Age: %.2f\n", floatAge)

	var myRune rune = 'A'
	fmt.Printf("Rune: %c\n", myRune)

	// array types
	var numbers [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Numbers: %v\n", numbers)

	// slice types
	var fruits []string = []string{"Apple", "Banana", "Cherry"}
	fmt.Printf("Fruits: %v\n", fruits)

	// map types
	var person map[string]string = map[string]string{
		"name": "John Doe",
		"age":  "30",
	}
	fmt.Printf("Person: %v\n", person)

	// struct types
	type Person struct {
		Name string
		Age  int
	}
	var p Person = Person{Name: "John Doe", Age: 30}
	fmt.Printf("Person Struct: %+v\n", p)
}
