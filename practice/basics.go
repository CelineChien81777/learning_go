package practice

import (
	"fmt"
	"strings"
)

// Practice file for Go basics:
// variables, constants, types, loops, conditionals

func Prac() {
	// #Loops#

	// 1. for loop
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	// 2. while loop - commented out (references undefined 'safe')
	// for safe.IsLocked() {
	//	time.Sleep(5 * time.Second)
	// }

	// 3. Loop through itm inside array or slice - commented out (undefined 'items')
	// for i, item := range items {
	//	fmt.Printf("Index: %d, Item: %v\n", i, item)
	// }

	// 4. dont care about the index
	// for _, item := range items {
	//	fmt.Printf("Item: %v\n", item)
	// }

	// 5. loop through map - commented out (undefined 'ThisIsMap')
	// for key, value := range ThisIsMap {
	//	fmt.Printf("Key: %s, Value: %v\n", key, value)
	// }

	// #Slice#
	s := []int{1, 2, 3, 4, 5}
	s = append(s, 6)
	_ = s[1:4] // slice a slice

	// #Maps#
	m := make(map[string]int)
	m["one"] = 1
	m["two"] = 2

	phrase := "A random phrase with some words. Some words appear more than once."
	counts := make(map[string]int)
	for _, word := range strings.Fields(phrase) {
		counts[word]++
	}

	fmt.Println(counts)
}
