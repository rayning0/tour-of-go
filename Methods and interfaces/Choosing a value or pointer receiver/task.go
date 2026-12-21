// 2 reasons to use a pointer receiver:

// 1. So method can modify the value its receiver points to.
// 2. To avoid copying value on each method call. This can be more efficient if the receiver is a large struct, for example.

package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// Both Scale and Abs are methods with receiver type *Vertex,
// even though Abs doesn't need to modify its receiver.

// In general, all methods on a given type should have either
// all value or all pointer receivers, not a mix of both.
// This is due to Interface requirements.
func (v *Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func (v *Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func main() {
	v := &Vertex{3, 4}
	fmt.Printf("Before scaling: %+v, Abs: %v\n", v, v.Abs())
	v.Scale(5)
	fmt.Printf("After scaling: %+v, Abs: %v\n", v, v.Abs())
}

// Before scaling: &{X:3 Y:4}, Abs: 5
// After scaling: &{X:15 Y:20}, Abs: 25
