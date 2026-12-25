package main

// Though Go has no classes, we can define "methods" on "types".
// Method is a function with a "receiver" argument

// May only declare a method with a receiver whose type is defined in SAME PACKAGE as the method.

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// Receiver is "(v Vertex)". Method is Abs(). Call it with v.Abs()
func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Besides structs, we can declare methods on non-struct types too!
type MyInt int

func (i MyInt) Abs() int {
	if i < 0 {
		return int(-i)
	}
	return int(i)
}

// Abs() written as a regular function. We'd call that with Abs(), not v.Abs()
// func Abs(v Vertex) float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

func main() {
	v := Vertex{3, 4}
	fmt.Println(v.Abs()) // 5

	f := MyInt(-10)
	fmt.Println(f.Abs()) // 10
}
