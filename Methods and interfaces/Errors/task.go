package main

import (
	"fmt"
	"time"
)

// Go programs express error state with "error" values. The "error" type is a built-in
// interface similar to fmt.Stringer. As with Stringer, fmt package seeks "error" interface
// when printing values:

// type error interface {
//     Error() string
// }

// Functions often return an "error" value, and calling code handles errors by
// testing if error is nil. err == nil means success; err != nil means failure.

// i, err := strconv.Atoi("42")
// if err != nil {
//     fmt.Printf("couldn't convert number: %v\n", err)
//     return
// }
// fmt.Println("Converted integer:", i)

type MyError struct {
	When time.Time
	What string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("at %v, %s", e.When, e.What)
}

func run() error {
	return &MyError{
		time.Now(),
		"it didn't work",
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err) // at 2026-12-26 22:59:15.170784 -0800 PST m=+0.000230251, it didn't work
	}
}
