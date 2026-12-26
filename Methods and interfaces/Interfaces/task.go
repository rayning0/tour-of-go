// Clearest video on Interfaces: https://www.youtube.com/watch?v=lh_Uv2imp14
// https://gobyexample.com/interfaces
// The "Tour of Go" interface examples are confusing. Skip them.

package main

import (
	"fmt"
)

// Interface: defines BEHAVIOR (methods) a type must follow, ignoring what the type actually is!

// Ex 1: Interface methods are like BUTTONS ON A DEVICE. We only care a device has Play(), On(), Off()
// buttons, but don't care if it's a music or TV device or how Play(), On(), Off() really work!
// The device is a BLACK BOX to us. This allows polymorphism and decoupling.
// Ex 2: A power outlet. Interface defines a contract: "If you have 2 prongs and
// accept 120V, I can power you." The power outlet doesn't care if you plug in a lamp, or laptop.

// If a type has all methods an interface requires, Go IMPLICITLY thinks that type implements
// that interface. We don't explicitly declare it.

// Any type with Speak() method automatically implements Animal interface! No extra keywords needed.
type Animal interface {
	Speak() string
}

// Interface Embedding (Interface Composition):
// Pet embeds Animal, so a type must implement BOTH Speak() and Play()
// to be a Pet. https://gobyexample.com/struct-embedding
type Pet interface {
	Animal
	Play() string
}

type Dog struct {
	name string
}

type Cat struct {
	age int
}

type ID int // Custom data types can implement interfaces too, not only structs!

func (d Dog) Speak() string {
	return fmt.Sprintf("Woof! I'm %s", d.name)
}

// Dog already has Speak(). Adding Play() makes Dog satisfy Pet interface too!
func (d Dog) Play() string {
	return fmt.Sprintf("%s fetches the ball", d.name)
}

func (c Cat) Speak() string {
	return fmt.Sprintf("Meow! I'm %d years old", c.age)
}

// Data type "ID" also implements Animal interface
func (id ID) Speak() string {
	return fmt.Sprintf("My ID is %d", id)
}

func MakeTalk(a Animal) {
	fmt.Println(a.Speak())
}

func PlayWithPet(p Pet) {
	fmt.Println(p.Speak()) // Method from embedded Animal interface
	fmt.Println(p.Play())  // Method from Pet interface
}

// Type Switch: like regular switch statement, but cases specify types (not values),
// and those values are compared against the type of value of given interface value.
func DetectAnimal(a Animal) {
	switch t := a.(type) {
	case Dog:
		fmt.Println("I'm a Dog")
	case Cat:
		fmt.Println("I'm a Cat")
	default:
		fmt.Println("I'm an unknown animal. Don't know type", t)
	}

}

func describe(a Animal) {
	fmt.Printf("value: %v, type: %T\n", a, a)
}

func main() {
	d := Dog{"Rover"}
	c := Cat{5}
	var id ID = 100
	// id := ID(100) <--- To define id with ":=", must do type conversion ID() on value

	MakeTalk(d)      // Woof! I'm Rover
	DetectAnimal(d)  // I'm a Dog
	MakeTalk(c)      // Meow! I'm 5 years old
	DetectAnimal(c)  // I'm a Cat
	MakeTalk(id)     // My ID is 100
	DetectAnimal(id) // I'm an unknown animal. Don't know type 100

	animals := []Animal{c, d, id}
	for _, animal := range animals {
		fmt.Println(animal.Speak())
		describe(animal)
	}
	// Meow! I'm 5 years old
	// value: {5}, type: main.Cat
	// Woof! I'm Rover
	// value: {Rover}, type: main.Dog
	// My ID is 100
	// value: 100, type: main.ID

	// Interface embedding: Dog is also a Pet since it implements Play()
	PlayWithPet(d)
	// Woof! I'm Rover
	// Rover is fetching the ball!
}
