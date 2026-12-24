// Plus examples from https://gobyexample.com/variadic-functions

package main

import (
	"fmt"
	"math"
)

// Functions are values too. They can be used as function arguments and return values.

func compute(fn func(float64, float64) float64) float64 {
	return fn(3, 4)
}

// Functions can return multiple values:

func vals() (int, int) {
	return 3, 7
}

func vals2() (b, a int) {
	a, b = 1, 2
	return b, a
	// return	<-- or could just say "return", since "b, a" are implied
}

// Variadic Functions: can be called with ANY number of arguments
// sum(nums...) passes your existing nums slice header directly into the
// function without allocating or copying a new backing array. So changing
// nums[i] inside sum() will also mutate the caller's slice.
func sum(nums ...int) { // ... packs comma-separated arguments into 1 slice nums
	fmt.Print(nums, " ")
	total := 0

	// nums[0] = 999 <-- changing nums[i] here also changes it in nums outside sum().

	// However, num in for loop is always a COPY! Changing any num in loop will NOT
	// change nums outside sum().
	for _, num := range nums {
		total += num
	}
	fmt.Println("sum:", total)
}

func main() {
	hypot := func(x, y float64) float64 {
		return math.Sqrt(x*x + y*y)
	}
	fmt.Println(hypot(5, 12)) // math.Sqrt(5*5 + 12*12) = 13

	fmt.Println(compute(hypot))    // math.Sqrt(3*3 + 4*4) = 5
	fmt.Println(compute(math.Pow)) // 3^4 = 81

	fmt.Println(vals())  // 3 7
	fmt.Println(vals2()) // 2 1

	sum(1, 2)    // [1 2] sum: 3
	sum(1, 2, 3) // [1 2 3] sum: 6
	nums := []int{1, 2, 3, 4}
	sum(nums...) // [1 2 3 4] sum: 10. ... unpacks slice into separate arguments
}
