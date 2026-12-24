package main

import "fmt"

func main() {
	sum := 0
	// standard "for" loop has 3 parts:
	// "init" statement: run before first iteration
	// "condition" expression: checked before each iteration
	// "post" statement: run at end of each iteration
	for i := 0; i < 4; i++ {
		sum += i
		fmt.Print(i) // 0123
	}
	fmt.Println(sum) // 6

	// loop in steps of 2
	for i := 0; i < 5; i += 2 {
		fmt.Print(i) // 024
	}
	fmt.Println()

	// loop backwards
	for i := 5; i > 0; i-- {
		fmt.Print(i) // 54321
	}
	fmt.Println()

	// Go has no "while" loop. Instead, use "for" loop without "init" and "post" parts
	i := 0
	for i < 3 {
		i++
		fmt.Print(i) // 123
	}
	fmt.Println()

	// Infinite loop, until we "break" out of it
	for {
		fmt.Println("loop")
		break
	}

	// Other way for “do this N times” iteration: range over an integer.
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

	// String (loop by raw UTF-8 bytes)
	s := "Go🚀"
	for i := 0; i < len(s); i++ {
		fmt.Printf("byte %d: 0x%x (%q)\n", i, s[i], s[i])
	}
	// byte 0: 0x47 ('G')
	// byte 1: 0x6f ('o')
	// byte 2: 0xf0 ('ð')
	// byte 3: 0x9f ('\u009f')
	// byte 4: 0x9a ('\u009a')
	// byte 5: 0x80 ('\u0080')
}
