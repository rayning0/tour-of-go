// Add https://gobyexample.com/slices examples
package main

import (
	"fmt"
	"slices"
)

// Slice: a dynamically-sized, flexible view into elements of an array.
// Slices are much more commonly used than arrays in Go.
// a[low:high] means a[low..high - 1]

// Go Slices: usage and internals
// https://go.dev/blog/slices-intro

// Type specification for slice is []T, where T is type of the elements of the slice. Unlike an array type, a slice type has no specified length.

// A slice literal is declared just like an array literal, but with no element count:

// letters := []string{"a", "b", "c", "d"}
// A slice can be created with the built-in function make(), which has signature

// func make([]T, len, cap) []T

// T is element type of the slice to be created. make() takes a type, a length, and an optional capacity. When called, make() allocates an array and returns a slice that refers to that array.

// var s []byte
// s = make([]byte, 5, 5)  // s == []byte{0, 0, 0, 0, 0}
// When the capacity argument is omitted, it defaults to the specified length. Shorter version of same code:

// s := make([]byte, 5)

// The length and capacity of a slice can be inspected using the built-in len and cap functions.

// len(s) == 5
// cap(s) == 5

func main() {
	nums := []int{1, 3, 5, 7}
	fmt.Println(nums[:2]) // [1 3]
	fmt.Println(nums[2:]) // [5 7]
	fmt.Println(nums[0:]) // [1 3 5 7]
	fmt.Println(nums[:0]) // []
	fmt.Println()

	primes := [6]int{2, 3, 5, 7, 11, 13}
	var s []int = primes[1:4] // means primes[1]..primes[3]
	fmt.Println(s)            // [3 5 7]
	fmt.Println()

	// -------Create a new slice in any of these 4 ways! -----------
	t := []string{} // len is 0. But now can't do t[0] = "ray", since len=0, cap=0.
	var u []string  // len is 0. But now can't do u[0] = "ray"

	// make([]T, len). Go automatically sets cap equal to len.
	v := make([]string, 2) // len=2, cap=2: ["", ""]. can do v[0] = "ray"
	v[0] = "ray"
	v[1] = "gan"

	// Make/fill slice in 1 line! Use this!!
	w := []string{"ray", "gan"} // [ray gan]
	fmt.Println(w)

	t = append(t, "ray", "gan") // [ray gan]. Or append 1 at a time: t = append(t, "ray")
	u = append(u, "ray", "gan") // [ray gan]

	fmt.Println()

	// Check if 2 slices are equal: Can't check t == u.
	// In Go, == is disallowed between 2 slices (though comparing "slice == nil" is OK)
	// since slices are mutable reference-like descriptors, making both shallow
	// and deep equality ambiguous, expensive, or unsafe for map keys.
	if slices.Equal(t, u) {
		fmt.Println("t == u")
	}

	// Delete element(s) from slice
	x := []string{"a", "b", "c", "d"}
	// slices.Delete(x, low, high) deletes elements from index low to high-1
	x = slices.Delete(x, 2, 4)
	fmt.Println(x) // [a b]

	// Delete element from slice by value
	y := []string{"ray", "gan", "sue", "gan"}
	y = slices.DeleteFunc(y, func(val string) bool {
		return val == "gan"
	})
	fmt.Println(y) // [ray sue]
	fmt.Println()

	// Copy nums to c
	c := make([]int, len(nums))
	copy(c, nums)
	fmt.Println(c) // [1 3 5 7]

	// May NOT use a slice as key for a map!
	// m := make(map[[]string]int)

	// In Go, any type that supports == can be used as a map key.
	// Since a slice's elements can be changed any time (s[0] = "changed"),
	// using slice as a map key breaks hash table lookups.
	// If the underlying array changed after insertion,
	// the key's hash would change and the map entry would become unreachable.
	// (The same rule applies to map and func types, which also disallow ==.)
	fmt.Println()

	// Multi-dimensional slices. All rows do NOT need same # of columns,
	// unlike multi-dimensional arrays!
	twoD := make([][]int, 3) // 3 rows. Col sizes may vary by row.
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}
	fmt.Println(twoD) // [[0] [1 2] [2 3 4]]

	grid := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(grid) // [[1 2 3] [4 5 6]]
}
