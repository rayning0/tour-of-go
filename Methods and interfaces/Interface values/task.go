package main

// "Interface value" is a 2-part box holding (specific value, specific type)
// so Go knows which specific version of a method to run at runtime.
// An interface variable is a pair of pointers:
// one to the underlying data and one to the specific type's method table.

// An interface variable is 16-byte value (two 8-byte pointers) stored in memory:
// 1. Data pointer: Points to specific value (&{Hello} or 3.141592653589793).
// 2. Type pointer (itab): Points to specific type's metadata (*main.T or main.F) so Go knows which M() method to call.

import (
	"fmt"
	"math"
)

type I interface {
	M()
}

type J interface{} // Empty interface (no methods). It takes any values of any type!
// Used by code to handle values of unknown type.
// Ex: fmt.Print takes any number of arguments of type "any".

type T struct {
	S string
}

func (t *T) M() {
	// Add if block! With it, i.M() has no error. Without it, i.M() in main() gives error.
	if t == nil { // pointers (like t), interfaces, slices, map, channels, functions can all be nil
		fmt.Println("t (value) is nil")
		return
	}
	fmt.Println(t.S)
}

// Alternative using value receiver "func (t T) M()":
// func (t T) M() {
// 	if t.S == "" {	// or t == (T{}). Can't use t == nil here, since a struct T can NEVER be nil!
// 		fmt.Println("t.S is empty")
// 		return
// 	}
// 	fmt.Println(t.S)
// }

// in main(), instead of:
// var t *T
// i = t

// use

// i = T{} or i = &T{}
// i.M()

type F float64

func (f F) M() {
	fmt.Println(f)
}

func main() {
	var i I

	// 1. Interfaces with real values: ----------------------------
	fmt.Println("1. Interfaces with real values:")

	i = &T{"Hello"}
	describe(i) // value: &{Hello}, type: *main.T
	i.M()       // Hello

	i = F(math.Pi)
	describe(i) // value: 3.141592653589793, type: main.F
	i.M()       // 3.141592653589793
	fmt.Println()

	// 2. Interface with nil value: ----------------------------
	fmt.Println("2. Interface with nil value:")

	// t (value) is nil, but interface i is NOT nil since its type is *main.T
	var t *T
	i = t       // Give i a concrete type (*main.T) so i.M() knows which M() to call
	describe(i) // value: <nil>, type: *main.T
	i.M()       // With "if t == nil", get "t (value) is nil" and NO error.
	// Without "if t == nil", get: "panic: runtime error: invalid memory address or nil pointer dereference"
	fmt.Println()

	// 3. Interface with no value nor type: ----------------------------
	fmt.Println("3. Interface with no value nor type:")

	var i2 I
	describe(i2) // value: <nil>, type: <nil>
	// i2.M()    // "panic: runtime error: invalid memory address or nil pointer dereference"
	fmt.Println("Running i2.M() here causes panic\n")

	// 4. Empty interface (no methods). Takes any values of any type! --------------
	fmt.Println("4. Empty interface (no methods). Takes any values of any type!")

	var j J
	describe(j) // value: <nil>, type: <nil>
	j = 42
	describe(j) // value: 42, type: int
	j = "hello"
	describe(j) // value: hello, type: string
	fmt.Println()

	// 5. nil interface error trap (wrong way vs. right way): ----------------------------
	fmt.Println("5. nil interface error trap (wrong way vs. right way):")

	errWrong := wrongWay(true)
	fmt.Printf("Work OK, yet returned errWrong (not nil): %v, %T\n", errWrong, errWrong) // (<nil>, *main.MyError)
	if errWrong != nil {
		fmt.Println("TRAP: errWrong not nil, though work is OK!")
		// fmt.Println(errWrong.Error()) <-- "PANIC: runtime error: invalid memory address or nil pointer dereference". e is nil, so e.msg crashes.
	}

	errRight := rightWay(true)
	fmt.Printf("Work OK. Returned errRight == nil: %v, %T\n", errRight, errRight) // (<nil>, <nil>)
	if errRight != nil {
		fmt.Println(errRight.Error())
	} else {
		fmt.Println("SAFE: errRight == nil if work OK!")
	}
}

// "any" and "interface{}" mean same thing! "any" is a "predeclared identifier," not reserved keyword.
// Predeclared Identifiers: Built-in names Go already declared for us (int, any, true, nil, len). We get them for free and can technically overwrite them (len := 5).

// v has type "any" (empty interface), which can hold value of any concrete type.
// describe(42) wraps value 42 in (42, int) tuple.
// describe("hello") wraps value "hello" in ("hello", string) tuple.
func describe(v any) {
	fmt.Printf("value: %v, type: %T\n", v, v)
}

// 1. Box it (i = t): Go puts t into the 2-part interface box:
// 	• i = (value: nil, type: *main.T)
// 2. Check box (i == nil): Is both its value and type nil?
// 	• No (type is *main.T), so i == nil is false. An interface is nil ONLY when BOTH value and type are nil.
// 3. Call the method (i.M()): Go opens the box, uses type (*main.T) to find the right M() function, and hands value (nil) to it:
// 	• Equivalent to calling (*T).M(nil)
// 4. Inside func (t *T) M(): t is now just the unwrapped value (nil), so t == nil is true.

type MyError struct {
	msg string
}

func (e *MyError) Error() string {
	return e.msg // Panics if e is nil!
}

// WRONG WAY: Declaring concrete pointer (*MyError) and returning it as interface (error).
// Even if OK, it returns (<nil>, *main.MyError), a NON-NIL err!
func wrongWay(ok bool) error {
	var err *MyError // nil pointer
	if !ok {
		err = &MyError{msg: "something broke"}
	}
	return err // if OK. WRONG! Returns (<nil>, *main.MyError). interface is NOT nil!
}

// RIGHT WAY: Always return explicit `nil` if OK, so returned error interface is (nil, nil).
func rightWay(ok bool) error {
	if !ok {
		return &MyError{msg: "something broke"}
	}
	return nil // if OK. SAFE: Returns (nil, nil)
}
