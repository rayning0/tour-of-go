package main

import "fmt"

type Vertex struct {
	X int
	Y int
}

func main() {
	v := Vertex{1, 2}
	p := &v // pointer to v (Vertex struct)

	// p.X really means (*p).X
	// Since it's cumbersome to write "(*p).X", Go lets us write "p.X" without
	// an explicit dereference. These pointers to structs are called "struct pointers,"
	// and they're automatically dereferenced.
	p.X = 1e9 // changes v.X to 1000000000.

	fmt.Println(v) // {1000000000 2}
}
