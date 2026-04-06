package main

import "fmt"

var maxRetries = 5

func main() {
	fmt.Print("Question 1:")
	fmt.Print(maxRetries)

	fmt.Print("\nQuestion 2: ")
	if(isEven(5) == true) {
		fmt.Print("Even number")
	} else {
		fmt.Print("Not Even Number")
	}

	fmt.Print("\nQuestion 3: ")
	fmt.Println(greet("PUNPUN"))

	fmt.Println("\nQuestion 4:")
	for i := 0; i <= 10; i++ {
		if(i % 2 == 0) {
			continue
		}
		fmt.Println(i)
	}

	fmt.Println("\nQuestion 5:")
	checkDay("Monday")
	checkDay("Friday")

	fmt.Println("\nQuestion 6:")
	for i := 0; i < 3; i++ {
		defer fmt.Println(i)
	}
	/*
	defer is a LIFO, or a stack - it is guaranteed to executed in reverse order. 
	It gets the first defer and puts it on some internal stack (probably, I don't know the gory details)
	and then puts the next defer on top of that one, and then when it hits the end of the function, it unwinds, starting at the top.
	*/

}

func isEven(n int) bool {
	if(n % 2 == 0) {
		return true;
	}

	return false;
}

func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Go 101", name)
}

func checkDay(day string) {
	switch day {
	case "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday":
		fmt.Println("It's weekday")
	case "Saturday", "Friday":
		fmt.Println("It's weekend")
	default:
		fmt.Println("Invaild Day")
	}
}