// All arrays have FIXED SIZES. They all must have LENGTHS declared when defined.
// Once created, arrays may NOT be resized.
// 99% of Go tasks use slices (dynamic sized), not arrays!
// With examples from https://gobyexample.com/arrays

package main

import "fmt"

type Vertex struct {
	X, Y int
}

func main() {
	var a [2]string
	a[0] = "Hello"
	a[1] = "World"
	fmt.Println(a[0], a[1]) // Hello World
	fmt.Println(a)          // [Hello World]

	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(primes) // [2 3 5 7 11 13]

	v := [3]Vertex{{1, 2}, {2, 3}, {3, 4}}
	fmt.Println(v) //[{1 2} {2 3} {3 4}]

	var nums [5]int
	fmt.Println("empty:", nums) // empty: [0 0 0 0 0]

	nums[4] = 100
	fmt.Println("set:", nums)      // set: [0 0 0 0 100]
	fmt.Println("get:", nums[4])   // get: 100
	fmt.Println("len:", len(nums)) // len: 5

	// With "...", compiler will count # of elements for us
	b := [...]int{1, 2, 3, 4, 5} // dcl: [1 2 3 4 5]
	fmt.Println("dcl:", b)

	// If you specify an index with ":", the elements in between will be zeroed.
	b = [...]int{100, 3: 400, 500} // idx: [100 0 0 400 500]
	fmt.Println("idx:", b)

	// 2-D Arrays. Example: 2 rows x 3 cols
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d:", twoD) // 2d: [[0 1 2] [1 2 3]]

	twoD = [2][3]int{
		{0, 1, 2},
		{1, 2, 3},
	}
	fmt.Println("2d:", twoD) // 2d: [[0 1 2] [1 2 3]]
}

// When should we use array instead of slice?

// Use Case									Use Array ([N]T)	Use Slice ([]T)
// General lists, buffers, API payloads							Yes (default choice)
// Fixed-size invariants (hashes, UUIDs, RGB)		Yes
// Map keys or == equality checks					Yes
// Isolated value copies (small structs/matrices)	Yes
// Dynamic resizing (append)									Yes

// 1. Fixed-Size Domain Data & Protocol Headers

// When collection's size is fixed, an array lets the Go compiler enforce that constraint at compile time:
// • Cryptography & Hashes: SHA-256 hashes are always 32 bytes ([32]byte), and UUIDs are always 16 bytes ([16]byte). Using [32]byte instead of []byte prevents accidental out-of-bounds panics or invalid slice lengths without needing runtime length checks.
// • RGB / RGBA Colors & Coordinates: A 3D point ([3]float64) or RGB pixel ([3]uint8) has a fixed number of dimensions.
// • Binary File / Network Packet Headers: Fixed-width protocol headers (e.g., [4]byte magic numbers) map cleanly onto arrays.

// 2. Using a Sequence as a map Key or Struct Field for Comparison

// In Go, slices can't compared with == and can't be used as map keys,
// while arrays are comparable (as long as their element type is comparable):

// // Valid! Arrays can be map keys.
// visited := make(map[[2]int]bool)
// visited[[2]int{3, 4}] = true

// // Invalid! map[[]int]bool is ERROR.

// 3. Value Semantics (Safe Copying Without Shared Backing Memory)

// • Slices are reference headers pointing to a shared underlying array;
// passing a slice to a function lets that function mutate the caller's elements.
// • Arrays are pure values. Assigning an array or passing it to a function copies the whole block of memory, guaranteeing the original can't be changed accidentally.

// 4. Performance & Zero Heap Allocation

// • Stack Allocation: Small, fixed-size arrays stay on the stack with no garbage collection overhead, while slices whose size isn't known at compile time often escape to the heap.
// • Cache Locality: A 2D array like [4][4]float64 is laid out as 1 contiguous block of 16 floats in memory, while a 2D slice ([][]float64) is a slice of pointers to separate slices scattered across memory.
