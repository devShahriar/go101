package main

import (
	"fmt"
)

// ============================================================
// TOPIC: Go Basics - Variables, Types, Control Flow, Strings
// ============================================================
// Q1: constant declare
const maxRetries = 5

// Q2: isEven function
func isEven(n int) bool {
	return n%2 == 0
}

// Q3: greet function
func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Golang.", name)
}

// Q4: main function to print the results
func main() {
	fmt.Println("maxRetries:", maxRetries)

	fmt.Println("isEven(0) =", isEven(0))
	fmt.Println("isEven(1) =", isEven(1))
	fmt.Println("isEven(2) =", isEven(2))

	fmt.Println(greet("Habibulla"))
}



// ============================================================
// PRACTICE QUESTIONS
// ============================================================
//
// Q1: Declare a constant called `maxRetries` with value 5.
//     Print it inside main().
//
// Q2: Write a function `isEven(n int) bool` that returns true
//     if n is even. Call it from main() with a few test values.
//
// Q3: Write a function `greet(name string) string` that returns
//     "Hello, <name>! Welcome to Go 101." using fmt.Sprintf.
//
// Q4: Use a for loop to print numbers 1 to 10. Skip even
//     numbers using `continue`.
//
// Q5: Write a switch statement that takes a day string
//     ("Monday", "Saturday", etc.) and prints whether it's
//     a weekday or weekend.
//
// Q6: What will this print? Why?
//     for i := 0; i < 3; i++ {
//         defer fmt.Println(i)
//     }
//     (Answer: 2, 1, 0 - defer is LIFO)
//
// ============================================================
