package main

import "fmt"

// make([]T, len). Go automatically sets cap equal to len.

func main() {
	a := make([]int, 5)
	printSlice("a", a) // a len=5 cap=5 [0 0 0 0 0]

	// To specify a capacity, use make([]T, len, cap):
	b := make([]int, 0, 5)
	printSlice("b", b) // b len=0 cap=5 []
	// Since len == 0, we can't fill it with b[0] = 1.

	c := b[:2]
	printSlice("c", c) // c len=2 cap=5 [0 0]

	d := c[2:5]
	printSlice("d", d) // d len=3 cap=3 [0 0 0]

	e := make([]int, 0, 5)
	printSlice("e", e) // e len=0 cap=5 []
	e = e[:cap(e)]     // cap(e) is max high limit = 5
	printSlice("e", e) // e len=5 cap=5 [0 0 0 0 0]

	// Drops first 1 value. Moves array pointer forward 2 spots, reducing cap by 1.
	// Now earlier 1st element [0] is NOT viewable by s again, no matter how we slice s!!
	e = e[1:]
	printSlice("e", e) // e len=4 cap=4 [0 0 0 0]
}

func printSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}
