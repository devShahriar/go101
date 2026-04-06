package main

import "fmt"

// ============================================================
// TOPIC: Go Basics - Variables, Types, Control Flow, Strings
// ============================================================

// Q1: Declare a constant called `maxRetries` with value 5.
//
//	Print it inside main().
const maxRetries = 5

// Q2: Write a function `isEven(n int) bool` that returns true
//
//	if n is even. Call it from main() with a few test values.
func isEven(n int) bool {
	if n%2 == 0 {
		return true
	}
	return false
}

// Q3: Write a function `greet(name string) string` that returns
//
//	"Hello, <name>! Welcome to Go 101." using fmt.Sprintf.
func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Go 101.", name)
}

// Q4: Use a for loop to print numbers 1 to 10. Skip even
//
//	numbers using `continue`.
func loopSkippingEven() {
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}
}

// Q5: Write a switch statement that takes a day string
//
//	("Monday", "Saturday", etc.) and prints whether it's
//	a weekday or weekend.
func findTheDay(day string) string {
	switch day {
	case "Friday":
		return "weekend"
	case "Saturday":
		return "weekend"
	case "Sunday":
		return "weekday"
	case "Monday":
		return "weekday"
	case "Tuesday":
		return "weekday"
	case "Wednesday":
		return "weekday"
	case "Thusday":
		return "weekday"
	default:
		return "not a valid day"
	}
}

func main() {

	fmt.Println(maxRetries)

	fmt.Println(isEven(5))
	fmt.Println(isEven(8))

	fmt.Println(greet("Asif Hossain"))

	loopSkippingEven()


	fmt.Println(findTheDay("Saturday"))
	fmt.Println(findTheDay("Sunday"))
	fmt.Println(findTheDay("Friday"))


	// Q6: What will this print? Why?
	//     for i := 0; i < 3; i++ {
	//         defer fmt.Println(i)
	//     }
	
	// Answer: 2, 1, 0
	// because defer is executed in LIFO order (last in, first out),
	// so the last deferred call (i=2) will be executed first, then 1 and then 0
}
