package main

import "fmt"

// A "Type Assertion" gives access to interface value's concrete value:

// t := i.(T)   <-- If i doesn't have type T, this statement causes panic.

// To test if interface value has a specific type T:

// t, ok := i.(T)

// If i hold type T, t will be its underlying value and ok == true.
// If not, ok == false and t == zero value of type T. No panic.

func main() {
	var i interface{} = "hello"

	s := i.(string)
	fmt.Println(s) // hello

	s, ok := i.(string)
	fmt.Println(s, ok) // hello true

	f, ok := i.(float64)
	fmt.Println(f, ok) // 0 false

	f = i.(float64) // "panic: interface conversion: interface {} is string, not float64"
}
