package main

import "fmt"

func main() {
	fmt.Println("counting")

	// Deferred calls run in LIFO order, a stack.
	// Since print statements defer from 0-9 in order,
	// They print in reverse order, 9-0.
	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}

// counting
// done
// 9
// 8
// 7
// 6
// 5
// 4
// 3
// 2
// 1
// 0
