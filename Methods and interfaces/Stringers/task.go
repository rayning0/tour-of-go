package main

import "fmt"

// If you define String() method on any type, fmt.Println(value of that type)
// will print value in your custom format!

// A common interface is Stringer, defined by the fmt package.

// A Stringer is a type that can describe itself as a string. The fmt package (and many others) seek this interface to print values.

// type Stringer interface {
//     String() string
// }

type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

func main() {
	a := Person{"Arthur Dent", 42}         // Arthur Dent (42 years)
	z := Person{"Zaphod Beeblebrox", 9001} // Zaphod Beeblebrox (9001 years)
	fmt.Println(a, z)
}
