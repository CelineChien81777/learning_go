package practice

import "fmt"

func Arrays() {

	// array `a` for exactly 5 ints. The type of elements and length are both part of the array's type.
	// defult = zero-valued, which for `int`s means `0`s.
	var a [5]int
	fmt.Println("emp:", a)

	// array[index] = value
	a[4] = 100
	fmt.Println("set:", a)
	fmt.Println("get:", a[4])

	// len()
	fmt.Println("len:", len(a))

	// initialize an array in one line.
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	// let compiler do the work
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b)

	// *** If you specify the index with `:`, the elements in between will be zeroed.
	b = [...]int{100, 3: 400, 500}
	fmt.Println("idx:", b)

	twoD := buildTwoD()
	fmt.Println("2d: ", twoD)

	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2d: ", twoD)
}

// build 2D array func
func buildTwoD() [2][3]int {
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	return twoD
}
