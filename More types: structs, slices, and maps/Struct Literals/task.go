package main

import (
	"fmt"
)

type Vertex struct {
	X, Y int
}

var (
	v = Vertex{X: 1, Y: 2}
	// Without "Name:" (positional syntax), you must pass every single field
	v1 = Vertex{1, 2} // has type Vertex =   {1 2}

	// With "Name:" syntax, you can skip fields you don't need yet.
	// They get set to 0, "", false, nil, etc:
	v2 = Vertex{X: 1} // Y:0 is implicit =   {1 0}
	v3 = Vertex{}     // X:0 and Y:0     =   {0 0}

	p = &Vertex{1, 2} // has type *Vertex = &{1 2}
)

func main() {
	fmt.Println(v1, v2, v3, p)
	// {1 2} {1 0} {0 0} &{1 2}

	// If you have named fields ("X:", "Y:"), their order is irrelevant.
	fmt.Println(Vertex{Y: 2, X: 1}) // {1 2}
}
