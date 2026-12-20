package main

import "fmt"

func main() {
	sum := 0
	for i := 0; i < 5; i++ {
		sum += i
		fmt.Println(i)
	}
	fmt.Println(sum)
	// 0
	// 1
	// 2
	// 3
	// 4
	// 10

	for i := 0; i < 5; i += 2 { // loop in steps of 2
		fmt.Print(i) // 024
	}
	fmt.Println()

	for i := 5; i > 0; i-- { // loop backwards
		fmt.Print(i) // 54321
	}
	fmt.Println()

	// Another way to do “do this N times” iteration: range over an integer.
	for i := range 3 {
		fmt.Print(i) // 012
	}
	fmt.Println()
	// Or this way
	for range 3 {
		fmt.Print("hello ") // hello hello hello
	}
	fmt.Println()

	for i := range 6 {
		if i%2 == 0 {
			continue // continue to next iteration of loop
		}
		fmt.Print(i) // 135
	}
}
