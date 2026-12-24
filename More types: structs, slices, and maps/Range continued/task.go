package main

import "fmt"

func main() {
	pow := make([]int, 4)

	// If only want index, skip 2nd variable "value".
	// Using 1 variable on left of ":=" returns only index
	for i := range pow {
		pow[i] = 1 << uint(i) // == 2**i
		fmt.Println(i)
	}
	// Only returns indices
	// 0
	// 1
	// 2
	// 3

	// You can skip index or value by assigning to _.
	// for i, _ := range pow
	// for _, value := range pow
	for _, value := range pow {
		fmt.Printf("%d\n", value)
	}
	// Only returns values
	// 1	= 2^0
	// 2	= 2^1
	// 4	= 2^2
	// 8	= 2^3
}
