package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// length from (0, 0) to (X, Y)
func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Pointer Receiver
// Scales X, Y by f. Changes original (X, Y) to (f*X, f*Y)
// To really change V outside this function, input MUST be pointer to Vertex (*Vertex).
// If input were (v Vertex), it only changes COPY of V. Outside Scale(), V wouldn't change.
func (v *Vertex) Scale(f float64) {
	v.X *= f
	v.Y *= f
}

func main() {
	v := Vertex{3, 4}
	fmt.Println(v.Abs()) // 5
	v.Scale(10)
	fmt.Println(v.Abs()) // 50
}
