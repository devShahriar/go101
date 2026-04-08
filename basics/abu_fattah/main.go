package main

import "fmt"

// ============================================================
// PRACTICE QUESTIONS
// ============================================================
// Q1: Declare a constant called `maxRetries` with value 5.
//     Print it inside main().

const maxRetries = 5

// Q2: Write a function `isEven(n int) bool` that returns true
//     if n is even. Call it from main() with a few test values.

func isEven(n int) bool {
	return n%2 == 0
}

// Q3: Write a function `greet(name string) string` that returns
//     "Hello, <name>! Welcome to Go 101." using fmt.Sprintf.

func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Go 101.", name)
}

// Q4: Use a for loop to print numbers 1 to 10. Skip even
//	numbers using `continue`.

func loopThroughOdds() {
	for i := 1; i < 11; i++ {
		if i%2 == 0 {
			continue
		}
	}
}

// Q5: Write a switch statement that takes a day string
//
//	("Monday", "Saturday", etc.) and prints whether it's
//	a weekday or weekend.

func isDayWeekend(day string) {
	switch day {
	case "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday":
		fmt.Println("Weekday")
	case "Friday", "Saturday":
		fmt.Println("Weekend")
	default:
		fmt.Println("Invalid day")
	}
}

// Q6: What will this print? Why?
//     for i := 0; i < 3; i++ {
//         defer fmt.Println(i)
//     }

//ANSWER:
// This will print: 2, 1, 0 - defer is executed in LIFO

// 	Go tracks defer using a linked list–like stack attached to each goroutine, where every deferred call is stored as a small runtime object (often called _defer) containing the function to run and a pointer to the next one.

// When a function executes a defer, Go creates one of these nodes and pushes it to the head of the goroutine’s defer chain (so it behaves like a stack / LIFO). At the same time, the runtime records which function frame this defer belongs to. When that function is about to return, Go walks this chain and executes only the defers registered by that function, popping them one by one from the top. Once done, control goes back to the caller, whose own defers will run when it returns.

func main() {
	fmt.Printf("Max Retries: %d \n", maxRetries)

	fmt.Printf("Is %d even?: %v \n", 5, isEven(5))
	fmt.Printf("Is %d even?: %v \n", 6, isEven(6))
	fmt.Printf("Is %d even?: %v \n", 7, isEven(7))

	greet("Fattah")

	loopThroughOdds()

	isDayWeekend("Sunday")
	isDayWeekend("Friday")

}
