package main

import "fmt"

Each append() in this example exceeds current capacity (len == cap),
forcing Go to allocate a brand-new, larger underlying array,
copy the existing elements over, and point s's header to the new address.

append(s, 2, 3, 4) ends with len=5 and cap=6 because 5 elements
require 40 bytes (5 × 8 bytes), and Go's memory allocator rounds
40 bytes up to its nearest 48-byte size class, which fits 6 ints.

func main() {
	var s []int
	printSlice(s) // len=0 cap=0 []

	• s header: { array: nil, len: 0, cap: 0 }. No backing array exists in memory yet.

	// append works on nil slices.
	s = append(s, 0)
	printSlice(s) // len=1 cap=1 [0]

	• Needed capacity: 0 + 1 = 1 (8 bytes on 64-bit).
	• Go allocates an 8-byte backing array (Array #1), writes 0 at index 0, and
	updates s to { array: &Array1, len: 1, cap: 1 }.

	// The slice grows as needed.
	s = append(s, 1)
	printSlice(s) // len=2 cap=2 [0 1]

	• Needed capacity: 1 + 1 = 2 (16 bytes). Since 2 > cap (1), Array #1 is full.
	• Go allocates a new 16-byte backing array (Array #2), copies 0 from Array #1,
	writes 1 at index 1, and points s to Array #2 (len=2, cap=2).
	Array #1 is abandoned for the garbage collector.

	// We can add more than one element at a time.
	s = append(s, 2, 3, 4)
	printSlice(s) // len=5 cap=6 [0 1 2 3 4]

	• Why len=5: You started with 2 elements (``) and appended 3 more (2, 3, 4),
	so len becomes 2 + 3 = 5.
	• Why cap=6 (and not 5 or 4):
		1. Target capacity: growslice sees oldCap = 2, and doubling gives 4,
		which isn't enough for 5 elements, so it bumps target capacity up to the required 5.
		2. Allocator size-class rounding: On 64-bit systems, 5 ints take 5 × 8 = 40 bytes.
		Go's heap allocator doesn't allocate arbitrary 40-byte chunks. It rounds 40 bytes up to the next standard size class, which is 48 bytes.
		3. Extra free slot: 48 bytes ÷ 8 bytes per int = 6 elements. Go gives you that 6th slot (cap=6) instead of wasting the extra 8 bytes of allocated block space.
	• Go allocates this 48-byte Array #3, copies ``, writes 2, 3, 4, and leaves 1 spare zeroed slot at index 5.

}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}

1. var s []int           ──► s: { ptr: nil, len: 0, cap: 0 }

2. s = append(s, 0)      ──► s: { ptr: 0x100, len: 1, cap: 1 } ──► [ 0 ] (8B)

3. s = append(s, 1)      ──► s: { ptr: 0x200, len: 2, cap: 2 } ──► [ 0 | 1 ] (16B)

4. s = append(s, 2,3,4)  ──► s: { ptr: 0x300, len: 5, cap: 6 } ──► [ 0 | 1 | 2 | 3 | 4 | _ ] (48B size class)
