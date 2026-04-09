package main

import (
	"fmt"
)

// ============================================================
// TOPIC: Go Basics - Variables, Types, Control Flow, Strings
// ============================================================

// --- EXAMPLE ---

var course = "Go 101" // package-level variable
const maxRetries = 5

func main() {
	fmt.Println("Welcome to", course)

	fmt.Println("The Const Value: ", maxRetries)
	isEven := isEven(4)
	fmt.Println(isEven)
	message := greet("Emon")
	fmt.Println(message)
}

func isEven(n int) bool {
	if n%2 == 0 {
		return true
	}
	return false
}

func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Go 101.", name)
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
