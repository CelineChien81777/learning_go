package practice

import "fmt"

func Recursion() {
	fmt.Println(fact(7))

	// anonymous functions can also be recursive, but requires
	// explicitly declaring a var to store the function before it's defined.
	var fib func(n int) int

	fib = func(n int) int {
		if n < 2 {
			return n
		}
		// since `fib` was declared above, Go knows which function to call here.
		return fib(n-1) + fib(n-2)
	}

	fmt.Println(fib(7))

	fmt.Println(fiboo(7))
}

// calls itself until it reaches the base case of fact(0).
func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}

func fiboo(n int) int {
	if n <= 1 {
		return n
	}

	return fiboo(n-1) + fiboo(n-2)
}
