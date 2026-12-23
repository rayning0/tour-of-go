package main

import "fmt"

// The zero value of a slice is nil.
// A nil slice has length and capacity of 0 and has no underlying array.

func main() {
	// We can define an empty slice these 2 ways:
	var s []int		OR		s := []int{}

	fmt.Println(s, len(s), cap(s)) // 	[] 0 0
	if s == nil {
		fmt.Println("nil!") //  nil!
	}

	But since len == 0, this definition WON'T let us fill array like this: s[0] = 5

	Instead, here are 4 ways to fill this empty slice:
	1. append()
	s = append(s, 5, 6)

	// 2. Initialize directly with a slice literal ******* Easiest way to create new slice!
	s = []int{5, 6} // But you could have defined it directly s := []int{5, 6}

	3. Reassign s with make([]T, len). Go automatically sets cap equal to len.
	s = make([]int, 2) // Allocates backing array with len=2, cap=2
	But you could have defined it directly s := make([]int, 2)
	s[0] = 5
	s[1] = 6

	4. Attach s to existing array. Since a slice is just a header pointing to an array,
	we can point s at a fixed-size array and assign elements later:
	arr := [2]int{} // create 2-element array
	s = arr[:]      // point s's header to arr (len=2, cap=2)
	s[0] = 5
	s[1] = 6
	But this is overkill. Easiest way to create a new slice is #2.

	fmt.Println(s) // [5 6]
}
