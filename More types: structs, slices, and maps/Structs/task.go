// add stuff from https://gobyexample.com/structs

package main

import "fmt"

type Vertex struct {
	X, Y int
}

type person struct {
	name string
	age  int
}

func newPerson(name string) *person {
	p := person{name: name, age: 42}
	return &p
}

func main() {
	fmt.Println(Vertex{1, 2})                   // {1, 2}
	fmt.Println(person{"Bob", 20})              // {Bob 20}
	fmt.Println(person{name: "Alice", age: 30}) // {Alice 30}
	fmt.Println(person{name: "Fred"})           // {Fred 0}
	fmt.Println(person{age: 30})                // { 30}
	fmt.Println(&person{name: "Ann", age: 40})  // &{Ann 40}
	fmt.Println(newPerson("Jon"))               // &{Jon 42}

	s := person{name: "Sean", age: 50}
	fmt.Println(s.name) // Sean

	s.age = 51
	fmt.Println(s) // {Sean 51}

	sp := &s
	sp.age = 52
	fmt.Println(*sp) // {Sean 52}

	// If a struct type is only used for a single value,
	// don’t have to give it a name. Its value can have anonymous struct type.
	// It's common for table-driven tests.
	dog := struct {
		name   string
		isGood bool
	}{
		"Rex",
		true,
	}
	fmt.Println(dog) // {Rex true}
}
