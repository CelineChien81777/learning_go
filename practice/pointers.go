package practice

import "fmt"

func Pointers() {
	i := 1
	fmt.Println("initial:", i)

	// zeroval gets a COPY of i — changes don't affect the original
	zeroval(i)
	fmt.Println("zeroval:", i)

	// &i gives the memory address of i (a pointer to i)
	// zeroptr receives that address and modifies the value at that address
	zeroptr(&i)
	fmt.Println("zeroptr:", i)

	// pointers can be printed — shows the memory address
	fmt.Println("pointer:", &i)

	fmt.Println("\n-- swap demo --")
	demoSwap()
}

// zeroval gets a copy of ival — the original is untouched
func zeroval(ival int) {
	ival = 0
}

// zeroptr gets a pointer (*int = pointer to an int).
// *iptr dereferences it: "go to that address and change the value there"
func zeroptr(iptr *int) {
	*iptr = 0
}

// ------- swap demo -------

// swapFail: takes copies of a and b — swaps the copies, originals unchanged
func swapFail(a, b int) {
	a, b = b, a
}

// swapPtr: takes addresses of a and b — swaps the real values in memory
func swapPtr(a, b *int) {
	*a, *b = *b, *a
}

func demoSwap() {
	x, y := 10, 20
	fmt.Println("before swapFail:", x, y)
	swapFail(x, y)
	fmt.Println("after  swapFail:", x, y) // still 10, 20 — nothing changed

	fmt.Println("before swapPtr: ", x, y)
	swapPtr(&x, &y)
	fmt.Println("after  swapPtr: ", x, y) // now 20, 10 — actually swapped!
}

// - & → address of
// - * in types → pointer to
// - * on a variable → value at this address
