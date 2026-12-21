package main

import "fmt"

func main() {
	i, j := 42, 2701

	p := &i // p points to i. p = memory address of i.
	fmt.Printf("%p and %p are both the SAME memory address of i\n", p, &i)
	// 0x349f643a6020 and 0x349f643a6020 are both the SAME memory address of i

	// "Dereferencing" a pointer means following its memory address to read OR modify actual value stored at that location.
	// 1. Reading i through pointer. *p basically means i.
	fmt.Println(*p) // 42
	// 2. Modifying i through pointer
	*p = 21        // Goes to i's memory address and overwrites 42 with 21.
	fmt.Println(i) // 21

	p = &j         // point p to memory address of j. now *p basically means j.
	*p = *p / 37   // divide j through the pointer. j = j / 37 = 2701 / 37 = 73
	fmt.Println(j) // 73

	num := 1
	fmt.Println("initial:", num) // 1

	zeroval(num)
	fmt.Println("zeroval:", num) // 1 <-- no change

	zeroptr(&num)
	fmt.Println("zeroptr:", num)  // 0 <-- resets num to 0
	fmt.Println("pointer:", &num) // memory address of num. Ex: 0x36c574b1a130

	p = new(50) // p = memory address of new variable whose value is 50. p has type *int
	// new() allocates a new, initialized variable and returns pointer to it.
	fmt.Println("value at *p", *p) // 50
	zeroptr(p)                     // resets *p to 0
	fmt.Println("value at *p", *p) // 0
}

// arguments passed to it by value. won't change the ival passed to it.
func zeroval(ival int) {
	ival = 0
}

// dereferences iptr. resets iptr to 0.
func zeroptr(iptr *int) {
	*iptr = 0
}
