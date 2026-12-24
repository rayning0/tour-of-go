// See https://gobyexample.com/range-over-built-in-types
package main

import "fmt"

var pow = []int{1, 2, 4, 8}

func main() {
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}

	// 2**0 = 1
	// 2**1 = 2
	// 2**2 = 4
	// 2**3 = 8

	// “do this N times”: range over an integer.
	for i := range 3 {
		fmt.Print(i) // 012
	}
	fmt.Println()

	// Or this way
	for range 3 {
		fmt.Print("hello ") // hello hello hello
	}
	fmt.Println()

	// "continue" skips iteration
	for i := range 6 {
		if i%2 == 1 {
			continue // continue to next iteration of loop
		}
		fmt.Print(i) // 024
	}
	fmt.Println()

	// for ... range (loop over slices, arrays, maps, strings, channels)
	nums := []int{10, 20, 30} // slice
	for i, num := range nums {
		fmt.Printf("Index %d: Num %d\n", i, num)
	}
	// Index 0: Num 10
	// Index 1: Num 20
	// Index 2: Num 30

	// Skip index. Only get vals.
	for _, num := range nums {
		fmt.Printf("%d ", num) // 10 20 30
	}
	fmt.Println()

	// Only get indices
	for i := range nums {
		fmt.Printf("%d ", i) // 0 1 2
	}
	fmt.Println()

	// Map: Gives key, val in random order
	ages := map[string]int{"Alice": 30, "Bob": 25}
	for name, age := range ages {
		fmt.Println(name, age)
	}
	// Alice 30
	// Bob 25

	// Map: Only loop over keys
	for name := range ages {
		fmt.Println(name)
	}
	// Alice
	// Bob

	// String (loops by runes (Unicode code points), not raw bytes)
	for i, r := range "Go🚀" {
		fmt.Printf("byte index %d, rune: %c, Unicode: %U\n", i, r, r)
	}
	// byte index 0, rune: G, Unicode: U+0047
	// byte index 1, rune: o, Unicode: U+006F
	// byte index 2, rune: 🚀, Unicode: U+1F680
}
