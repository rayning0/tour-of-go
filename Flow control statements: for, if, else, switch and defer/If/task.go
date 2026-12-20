package main

import (
	"fmt"
	"math"
	// "math/cmplx"
)

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func main() {
	// fmt.Println(cmplx.Sqrt(-4))   // directly print sqrt of complex number
	fmt.Println(sqrt(2), sqrt(-4))
}
