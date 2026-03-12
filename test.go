package main

import "fmt"

func main() {
	// Anonymous function assigned to a variable
	greet := func(name string) {
		fmt.Printf("Hello, %s!\n", name)
	}
	greet("World")

	// Anonymous function with return value
	add := func(a, b int) int {
		return a + b
	}
	result := add(5, 3)
	fmt.Printf("5 + 3 = %d\n", result)

	// Anonymous function executed immediately
	func(msg string) {
		fmt.Println(msg)
	}("This runs immediately")
}