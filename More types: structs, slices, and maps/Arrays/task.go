// All arrays have FIXED SIZES. They all must have LENGTHS declared when defined.
// Once created, arrays may NOT be resized.
// 99% of Go tasks use slices (dynamic sized), not arrays!
// With examples from https://gobyexample.com/arrays

// https://go.dev/blog/slices-intro
// Go’s arrays are values. An array variable denotes the entire array; it's not a pointer to the first array element (as would be the case in C). So when you assign or pass around an array value you make a copy of the whole array's contents. Arrays are a sort of struct but with indexed rather than named fields: a fixed-size composite value.

// An array literal can be specified like:

// b := [2]string{"Penn", "Teller"}
// Or, you can have the compiler count the array elements for you:

// b := [...]string{"Penn", "Teller"}
// In both cases, the type of b is [2]string.

// ---------------
// In memory, a Go array is simply a single, contiguous block of bytes holding the elements directly side by side—with no header, pointer, length, or capacity metadata.

// Unlike a slice (a 24-byte header pointing to an array), an array variable is the entire block of data. For example, var a [4]int64 occupies 32 consecutive bytes (4 elements × 8 bytes each) directly wherever a is allocated (usually on the stack unless it escapes to the heap)

// Array vs. Slice in Memory

// Attribute				Array ([4]int64)											Slice ([]int64 of len 4)

// In-memory structure		Raw elements only											24-byte header (ptr, len, cap) + separate backing array
// Total memory footprint	32 bytes													56 bytes (24-byte header + 32-byte array)
// Assignment (b := a)		Copies all 32 bytes into new independent array				Copies only 24-byte header; both slices share 32-byte array
// Passing to a function	Copies whole array by value (unless passed as *[4]int64)	Copies only the 24-byte header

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
