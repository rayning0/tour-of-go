package main

import "fmt"

// Type Switch: like regular switch statement, but to run code based on
// varaible types (not values). Those values are compared against the type
// of value held by given interface value.

func do(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("int type: Twice %v is %v\n", v, v*2)
	case string:
		fmt.Printf("string type: %q is %v bytes long\n", v, len(v))
	default:
		fmt.Printf("I don't know about type %T!\n", v)
	}
}

func main() {
	do(21)      // int type: Twice 21 is 42
	do("hello") // string type: "hello" is 5 bytes long
	do(true)    // I don't know about type bool!

	// Type switch without helper function do():
	y := "hello"
	switch v := any(y).(type) {
	case int:
		fmt.Println("Type is int:", v)
	case string:
		fmt.Println("Type is string:", v) // Type is string: hello
	}
	// - Concrete variable (y): Just "hello" (no interface box → y.(type) fails to compile).
	// - Interface conversion (any(y)): Wraps "hello" into ("hello", string) interface tuple. Converts y to empty interface{}.
	// - .(type) reads type slot (string) and unboxes v

	var i any = "hello" // any and interface{} mean same thing

	// 1. Unsafe type assertion: 1 return value
	s := i.(string)
	fmt.Println("Asserted string:", s) // hello
	// f := i.(float64)
	// fmt.Println(f) <-- panic: interface conversion: interface {} is string, not float64

	// 2. Safe type assertion: 2 return values
	s2, ok := i.(string)
	fmt.Printf("String? %t, val: %s\n", ok, s2) // String? true, val: hello
	f, ok := i.(float64)
	fmt.Printf("Float64? %t, val: %v\n", ok, f) // Float64? false, val: 0

	// Simplest 1-liner to get variable type
	x := 42
	fmt.Printf("Type: %T\n", x)     // Type: int
	typeStr := fmt.Sprintf("%T", x) // saves "int" as string
	fmt.Println(typeStr)

}
