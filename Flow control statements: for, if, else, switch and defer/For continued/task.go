package main

import "fmt"

func main() {
	sum := 1

	// init and post parts of "for" loop are optional!
	// Acts just like "while" loop

	// for ; sum < 1000; {
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)
}
