package main

// An interface value is a 2-part box holding (specific value, specific type)
// so Go knows which specific version of a method to run at runtime.
// The (value, type) tuple: Under the hood, an interface variable is a pair of pointers:
// one to the underlying data and one to the specific type's method table.

// An interface variable is actual 16-byte value (two 8-byte pointers) stored in memory:
// 1. Data pointer: Points to specific value (&{Hello} or 3.141592653589793).
// 2. Type pointer (itab): Points to specific type's metadata (*main.T or main.F) so Go knows which M() method to call.

import (
	"fmt"
	"math"
)

type I interface {
	M()
}

type T struct {
	S string
}

func (t *T) M() {
	fmt.Println(t.S)
}

type F float64

func (f F) M() {
	fmt.Println(f)
}

func main() {
	var i I

	i = &T{"Hello"}
	describe(i) // value: &{Hello}, type: *main.T
	i.M()       // Hello

	i = F(math.Pi)
	describe(i) // value: 3.141592653589793, type: main.F
	i.M()       // 3.141592653589793
}

func describe(i I) {
	fmt.Printf("value: %v, type: %T\n", i, i)
}
