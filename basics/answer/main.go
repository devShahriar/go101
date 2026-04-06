package main

import (
	"fmt"
	"time"
)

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

func isEven(n int) bool {
	return n%2 == 0
}

func main() {
	// Q1: Answer
	const maxRetries = 5
	fmt.Println(maxRetries)


	// Q2: Answer

	// Declare the function outside main()
	
	fmt.Println(isEven(4))
	fmt.Println(isEven(5))

	isEven2 := func(n int) bool {
		return n%2 == 0
	}
	fmt.Println(isEven2(4))
	fmt.Println(isEven2(5))

	// Q3: Answer
	greet := func(name string) string {
		return fmt.Sprintf("Hello, %s! Welcome to Go 101.", name)
	}
	fmt.Println(greet("Bishal"))
	// => SprintF function we give a string format and all the variable use in that string at the end and all the variable we passed will map or replace with that variable
	
	// => there are 5 different letter we use for different data type (%s = for string, %d = for integer/decimal, %f = for float, %t = for boolean, %v = for all data type, %x = for hexadecimal, %X = for uppercase hexadecimal, %c = for binary character, %o = for octal)

	// Q4: Answer
	for i := 1; i <= 10; i++ {
		if isEven(i) {
			continue
		}
		fmt.Println(i)
	}

	// loop using range
	// for i := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10} {
	// 	if isEven(i) {
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// Q5: Answer
	checkWeekday := func(day time.Weekday) string {
		switch day {
		case time.Saturday, time.Sunday:
			return "Weekend"
		default:
			return "Weekday"
		}
	}
	fmt.Println(checkWeekday(time.Saturday))
	fmt.Println(checkWeekday(time.Monday))

	// Q6: Answer
	// => defer is a keyword in Go that is used to delay the execution. what comes first defer send that at the last then if another comes then the second one will be the new last element and ( 😐😐 bangla: first a jai value ta asbe oita  last position a rakbe then jode r akta value ase tyle aita last position a jabe and purano ta last r age chole asbe ai vabe stack hoba and execution ses a first r gula sobar last a and last r gula sobar first a chole asbe)

}
