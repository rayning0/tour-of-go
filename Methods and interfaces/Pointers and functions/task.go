package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// Changed Abs() and Scale() to functions.
// Previously they were pointer receivers.
func Abs(v Vertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// To really change V outside this function, input MUST be pointer to Vertex (*Vertex).
// If input were (v Vertex), it only changes COPY of V. Outside Scale(), V wouldn't change.
func Scale(v *Vertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func main() {
	v := Vertex{3, 4}
	fmt.Println(Abs(v)) // 5

	// Input to Scale() must be POINTER to v (&v), not v, for v to really change
	Scale(&v, 10)

	fmt.Println(Abs(v)) // 50
}
