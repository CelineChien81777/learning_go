package practice

import "fmt"

// Practice file for functions:
// parameters, return values, multiple returns, variadic functions

func printing() {
    var i int = 3
    j := 4          // j is an int
    s := "hello"    // s is a string
    a := add(2, 3)  // a is an int
    fmt.Println(i, j, s, a)
}

func add(x, y int) int {
    return x + y
}

func New() *Person {
	return &Person{
		Name: "John",
		Age:  30,
	}
}