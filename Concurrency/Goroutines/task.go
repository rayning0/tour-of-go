//go:build ignore

package main

import (
	"fmt"
	"time"
)

func say(s string) {
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Print(s + " ")
	}
}

func main() {
	go say("world")
	say("hello")

	// Goroutine for anonymous function:
	// go func(msg string) {
	//     fmt.Println(msg)
	// }("going")
}

// OUTPUT (non-deterministic):
// world hello hello world world hello hello world world hello
