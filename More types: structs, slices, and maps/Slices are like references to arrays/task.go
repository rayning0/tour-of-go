package main

import "fmt"

// Slices are like references to arrays
// A slice does not store any data! It just describes part of an underlying array.
// Changing elements of a slice changes the corresponding elements of its underlying array.
// Other slices that share the same underlying array will see those changes.

func main() {
	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names) // [John Paul George Ringo]

	a := names[0:2]
	b := names[1:3]
	fmt.Println(a, b) // [John Paul] [Paul George]

	b[0] = "XXX"
	fmt.Println(a, b)  // [John XXX] [XXX George]
	fmt.Println(names) // [John XXX George Ringo]
}

// In memory, a slice is a 3-word (24-byte on 64-bit systems) header struct that points to a separate, contiguous underlying array holding the actual elements.

// 1. The Slice Header (24 Bytes)

// When you declare a slice variable (ex: s := make([]int64, 3, 5)), Go stores a lightweight descriptor, not the elements themselves. The runtime represents this header as:

// type slice struct {
//     array unsafe.Pointer // 8 bytes: memory address of the first element in the slice
//     len   int            // 8 bytes: number of accessible elements (3)
//     cap   int            // 8 bytes: total slots available from pointer to end of array (5)
// }

// 2. The Underlying Array

// Elsewhere in memory (often on heap if the slice escapes, or on stack if its size is small and known at compile time), Go allocates a contiguous block of memory for the actual elements:

// • Contiguous layout. Elements sit side by side in memory (e.g., for int64, each element is 8 bytes apart), making index lookups O(1) pointer arithmetic.
// • Bounds checking. Accessing s[3] panics at runtime because index 3 >= len, even though cap has allocated space at that address.

// Slice Header (on stack)			Underlying Array (contiguous memory block)
// array: memory address ------->  [10, 20, 30, 0, 0]
// len: 3							<--len(3)->
// cap: 5							<--cap(5)------->

// 3. Practical Consequences of This Layout

// • Cheap function calls. Passing a slice to a function copies only the 24-byte header by value, not the underlying array. Modifying s[0] inside the function mutates the shared array, while append only updates the caller's header if you return and reassign it.
// • Sub-slicing shifts the pointer. Creating s2 := s[1:3] creates a new 24-byte header whose array pointer points directly to index 1 of the same backing array, with len: 2 and cap: 4.

// 4. What happens in memory when you append() a slice:

// When append exceeds a slice's capacity (len == cap), Go allocates a brand-new, larger underlying array, copies the existing elements over, and updates the slice header to point to the new memory address.

// Go Slices: usage and internals
// https://go.dev/blog/slices-intro

// The slice type is an abstraction built on top of Go’s array type, and so to understand slices we must first understand arrays.

// A slice is a descriptor of an array segment. It consists of a pointer to the array, the length of the segment, and its capacity (max length of the segment).

// Slicing does not copy the slice’s data. It creates a new slice value that points to the original array. This makes slice operations as efficient as manipulating array indices. Therefore, modifying the elements (not the slice itself) of a re-slice modifies the elements of the original slice.

// A slice cannot be grown beyond its capacity. Attempting to do so will cause a runtime panic, just as when indexing outside the bounds of a slice or array. Similarly, slices cannot be re-sliced below zero to access earlier elements in the array.
