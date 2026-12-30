package main

import "fmt"

func sum(s []int, c chan int) {
	sum := 0
	for _, v := range s {
		sum += v
	}
	c <- sum // send sum to c
}

func main() {
	s := []int{7, 2, 8, -9, 4, 0}

	c := make(chan int)
	go sum(s[:len(s)/2], c) // sums 1st half of slice = 17
	go sum(s[len(s)/2:], c) // sums 2nd half of slice = -5
	x, y := <-c, <-c        // receive from c

	fmt.Println(x, y, x+y) // -5 17 12
}

// func main() {
// 	ch := make(chan string)

// 	go func() {
// 		ch <- "ping"        // blocks until main() receives
// 	}() // must have () at end to immediately call function

// 	// ...Also OK...
// 	// go func(msg string) {
// 	// 	ch <- msg
// 	// }("ping")

// 	msg := <-ch             // blocks until goroutine sends
// 	fmt.Println(msg) // ping
// }
