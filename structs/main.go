package main

import "fmt"

// ============================================================
// TOPIC: Structs - Composition, Embedding, Nested Structs
// ============================================================

// --- EXAMPLE ---

type Address struct {
	City    string
	Country string
}

type Person struct {
	Name    string
	Age     int
	Address Address // nested struct
}

type Employee struct {
	Person // embedded struct (field promotion)
	Role   string
	Salary int
}

func main() {
	// Struct literal
	// person := Person{
	// 	Name: "Rob",
	// 	Age:  45,
	// 	Address: Address{
	// 		City:    "San Francisco",
	// 		Country: "USA",
	// 	},
	// }
	// fmt.Printf("Person: %+v\n", person)
	// fmt.Println("City:", person.Address.City)

	// // Struct embedding - fields are promoted
	// employee := Employee{
	// 	Person: person,
	// 	Role:   "Engineer",
	// 	Salary: 160000,
	// }

	// // Access promoted fields directly
	// fmt.Println("Name:", employee.Name)         // promoted from Person
	// fmt.Println("City:", employee.Address.City) // promoted through Person
	// fmt.Printf("Full: %s, %s, $%d\n", employee.Name, employee.Role, employee.Salary)

	// // Structs are value types (copied on assignment)
	// p2 := person
	// p2.Name = "Alice"
	// fmt.Println("Original:", person.Name) // still "Rob"
	// fmt.Println("Copy:", p2.Name)         // "Alice"
}

// ============================================================
// PRACTICE QUESTIONS
// ============================================================
//
// Q1: Create a `Book` struct with Title, Author, and Pages.
//     Create an instance and print it.

type Book struct {
	Title  string
	Author string
	Pages  int
}

var LevelUpBook Book = Book{
	Title:  "Start with your first GO project",
	Author: "Irfan",
	Pages:  210,
}

func init() {
	fmt.Println("%v", LevelUpBook)
}

//
// Q2: Create a `Library` struct that has a Name and a slice
//     of Books ([]Book). Add 3 books and loop through them.

type Library struct {
	Name  string
	Books []Book
}

var LevelUpBook2 Book = Book{
	Title:  "Start with your first GO project 2024",
	Author: "Irfan",
	Pages:  220,
}

var LevelUpBook3 Book = Book{
	Title:  "Start with your first GO project 2026",
	Author: "Irfan",
	Pages:  240,
}

var myLibrary Library = Library{
	Name: "Data Structure",
	Books: []Book{
		LevelUpBook,
		LevelUpBook2,
		LevelUpBook3,
	},
}

func init() {
	for _, book := range myLibrary.Books {
		fmt.Printf("\nTitle: %s\nAuthor: %s\nPages: %d\n", book.Title, book.Author, book.Pages)
	}
}

//
// Q3: Create a `Student` struct that embeds `Person` and adds
//     a `GPA` field. Show that you can access Name directly.

func init() {

	type Student struct {
		Person
		GPA float64
	}

	var irfan Student = Student{
		Person: Person{
			Name: "Irfan",
			Age:  24,
			Address: Address{
				City:    "Uttara, Dhaka",
				Country: "Bangladesh",
			},
		},
		GPA: 3.02,
	}

	fmt.Println(irfan.Name)
}

//
// Q4: Write a function `newPerson(name string, age int) *Person`
//     that returns a pointer to a new Person. Why might you
//     return a pointer instead of a value?

func newPerson(name string, age int) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}
// Ans: Because i want to modify it later

//
// Q5: What happens when you compare two structs with ==?
//     Try comparing two Person values. Does it work?
//     (Hint: it works if all fields are comparable)

// Ans: Yes it will work because bydefault struct is value type
// example
type Address2 struct {
	City    string
	Country string
}

type Person2 struct {
	Name    string
	Age     int
	Address Address2
}

func init() {
	p1 := Person2{
		Name: "Irfan",
		Age:  20,
		Address: Address2{
			City:    "Dhaka",
			Country: "Bangladesh",
		},
	}

	p2 := Person2{
		Name: "Irfan",
		Age:  20,
		Address: Address2{
			City:    "Dhaka",
			Country: "Bangladesh",
		},
	}

	println(p1 == p2) // true
} 

//
// Q6: Create an anonymous struct inline:
//     config := struct{ Host string; Port int }{"localhost", 8080}

func init() {

	config := struct {
		Host string
		Port int
	}{"localhost", 8080}

	fmt.Println(config)
}

//
// ============================================================
