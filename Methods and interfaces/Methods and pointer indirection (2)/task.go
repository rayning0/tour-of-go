// Reverse of "Methods and pointer indirection (1)"

package main

import (
	"fmt"
	"math"
)

type Vertex struct {
	X, Y float64
}

// Methods with value receivers take EITHER value or pointer
// as the receiver when they are called
// v.Abs() is OK
// p := &v
// p.Abs() is OK
func (v Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Functions with a value argument MUST take a value, not pointer:
// AbsFunc(v)  // OK
// AbsFunc(&v) // WRONG!
func AbsFunc(v Vertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func main() {
	v := Vertex{3, 4}
	fmt.Println(v.Abs())    // 5
	fmt.Println(AbsFunc(v)) // 5

	p := &Vertex{4, 3}

	// Go interprets p.Abs() as (*p).Abs(). Go dereferences p for us!
	fmt.Println(p.Abs()) // Go runs (*p).Abs() = Vertex{4, 3}.Abs() = 5

	// *p = Vertex{4, 3}. So AbsFunc(*p) = AbsFunc(Vertex{4, 3}) = 5
	fmt.Println(AbsFunc(*p))
}
