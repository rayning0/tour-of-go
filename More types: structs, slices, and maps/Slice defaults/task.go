package main

import "fmt"

// When slicing, you may omit the high or low bounds to use their defaults instead.
// Default is 0 for low bound and length of slice for the high bound.

func main() {
	s := []int{2, 3, 5, 7, 11, 13}

	fmt.Println(s[1:4]) // [3 5 7]
	fmt.Println(s[:2])  // [2 3]
	fmt.Println(s[1:])  // [3 5 7 11 13]
	fmt.Println(s[:])   // [2 3 5 7 11 13]

	// For array "var a [10]int", all these slices mean same thing!
	// a[0:10]
	// a[:10]
	// a[0:]
	// a[:]
}

// For a[low:high]
// Omitting low defaults to 0. Omitting high defaults to len(a).
// So a[:] = a[0:len(a)] = a
