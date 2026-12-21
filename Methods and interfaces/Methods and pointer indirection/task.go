package main

import "fmt"

type Vertex struct {
	X, Y float64
}

// Methods with pointer receivers may take EITHER value or pointer
// as the receiver when they are called
// v.Scale(2) is OK
// p := &v
// p.Scale(3) is OK
func (v *Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

// Functions with pointer argument MUST take a pointer, not value:
// ScaleFunc(v, 10)  // WRONG!
// ScaleFunc(&v, 10) // OK
func ScaleFunc(v *Vertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func main() {
	v := Vertex{3, 4}

	// though v is a value, not pointer, Scale() method with pointer receiver
	// is called automatically. Go interprets v.Scale(5) as (&v).Scale(5)
	// since Scale() has a pointer receiver.
	v.Scale(2) // v changes to {6, 8}

	ScaleFunc(&v, 10)
	fmt.Println(v) // {60 80}

	p := &Vertex{4, 3}
	p.Scale(3)      // p changes to &{12 9}  <-- pointer to struct {12 9}
	ScaleFunc(p, 8) // p changes to &{96 72}
}

// So both Scale() and ScaleFunc() really change their inputs!

// Call					What you write	What Go does	Why it works
// On pointer (*Vertex)	p.Scale(3)		p.Scale(3)		p is already a *Vertex pointer.
// On value (Vertex)	v.Scale(2)		(&v).Scale(2)	Go takes v's address, since Scale has pointer receiver.

// This automatic conversion works in reverse too!
// If method has a value receiver like func (v Vertex) Abs() float64,
// calling p.Abs() on a pointer is seen by Go as (*p).Abs().
