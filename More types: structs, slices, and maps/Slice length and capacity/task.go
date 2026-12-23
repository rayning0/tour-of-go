package main

import "fmt"

// The length of a slice is number of elements it contains.
// The capacity of a slice is number of elements in underlying array, counting from first element in the slice.

// For s[low:high]
// Omitting low defaults to 0.
// Omitting high defaults to len(s).
// So s[2:] = s[2:len(s)]

// When we keep reassigning s to a new slice, len and cap keep getting overwritten!

func main() {
	s := []int{2, 3, 5, 7, 11, 13}
	printSlice(s) // len=6 cap=6 [2 3 5 7 11 13]

	// Slice the slice to give it zero length.
	s = s[:0]
	printSlice(s) // len=0 cap=6 []

	// Extend its length.
	s = s[:4]
	// Though len(s) was 0, Go allows slicing up to max of cap(s) = 6,
	// so s[:4] expands the window back out to cover indices 0-3 ([2 3 5 7]).

	printSlice(s) // len=4 cap=6 [2 3 5 7]

	// s = s[:7]	// panic: runtime error: slice bounds out of range [:7] with capacity 6

	BEFORE: s = s[2:]  (right after s = s[:4] --> len=4, cap=6)

	Slice Header (s)                      Underlying Array (stays fixed in memory)
	┌──────────────────────┐              Address: 0x100   0x108   0x110   0x118   0x120   0x128
	│ array: 0x100 ────────┼─────────────►        ┌───────┬───────┬───────┬───────┬───────┬───────┐
	│ len:   4             │                      │   2   │   3   │   5   │   7   │  11   │  13   │
	│ cap:   6             │                      └───────┴───────┴───────┴───────┴───────┴───────┘
	└──────────────────────┘                       ◄───────── len (4) ───────────►
	                                               ◄────────────────── cap (6) ──────────────────►

	// Drop first 2 values. Moves array pointer forward 2 spots (reducing cap by 2).
	// Now earlier 2 elements [2 3] are NOT viewable by s again, no matter how we slice s!!
	s = s[2:]
	// For s[low:high], omitting high means 	s[low:len(s)] 		   *****************
	// Since s had len of 4 entering this line. s[2:] = s[2:4] = [5 7] *****************

	AFTER: s = s[2:]   (len=2, cap=4)

	Slice Header (s)                      Underlying Array (same block, untouched)
	┌──────────────────────┐              Address: 0x100   0x108   0x110   0x118   0x120   0x128
	│ array: 0x110 ────────┼─────────────────────►┌───────┬───────┬───────┬───────┬───────┬───────┐
	│ len:   2             │                      │   2   │   3   │   5   │   7   │  11   │  13   │
	│ cap:   4             │                      └───────┴───────┴───────┴───────┴───────┴───────┘
	└──────────────────────┘                       ▲               ▲               ▲               ▲
	                                               └─── Dropped ──┘◄── len (2) ───►│               │
	                                               (Unreachable)   ◄─────────── cap (4) ──────────►

	printSlice(s) // len=2 cap=4 [5 7]

	// Instead of s = s[2:], if after s = s[:4] above, we do
	// s = s[2:cap(s)] = s[2:6] = [5 7 11 13], then it shows all 4 right elements of underlying array

	BEFORE: s = append(s, 99)  -->  s has len=2, cap=4
	Address:  0x100   0x108   0x110   0x118   0x120   0x128
	         ┌───────┬───────┬───────┬───────┬───────┬───────┐
	         │   2   │   3   │   5   │   7   │  11   │  13   │
	         └───────┴───────┴───────┴───────┴───────┴───────┘
								▲
								│
						s: { array: 0x110, len: 2, cap: 4 }

	s = append(s, 99)
	// Reuses same previous s array of [5 7] (len 2 < cap 4), so array pointer does NOT move.
	// Remember, s[2:] moved array pointer forward 2 spots, making [2 3] not viewable!
	// Since s is only [5 7] now, append() overwrites 11 in its underlying array with 99,
	// increasing len to 3 while cap stays 4.
	printSlice(s) // len=3 cap=4 [5 7 99]

	AFTER: s = append(s, 99)   -->  s has len=3, cap=4
	Address:  0x100   0x108   0x110   0x118   0x120   0x128
	         ┌───────┬───────┬───────┬───────┬───────┬───────┐
	         │   2   │   3   │   5   │   7   │  99   │  13   │  <-- 11 is overwritten!
	         └───────┴───────┴───────┴───────┴───────┴───────┘
								▲
								│
						s: { array: 0x110, len: 3, cap: 4 }

	// Re-slice up to max of cap(s) (show hidden 13 of underlying array)
	s = s[:4]     // or s = s[:cap(s)]
	printSlice(s) // len=4, cap=4 [5 7 99 13]
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}
