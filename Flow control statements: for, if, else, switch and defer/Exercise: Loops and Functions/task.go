package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	var delta = 1e-6
	z := x
	// Problem asks us to loop at least 10 times:
	// for range 10 {
	//    z -= (z*z - x) / (2*z)
	// }

	// More precise: Loop till diff between current and next versions of z < delta
	n := 0.0
	count := 0
	for math.Abs(n-z) > delta {
		n, z = z, z-(z*z-x)/(2*z)
		count++
	}
	fmt.Println("count:", count) // it only takes 5 loops to hit delta's precision!
	return z
}

func main() {
	const x = 2
	mine, theirs := Sqrt(x), math.Sqrt(x)
	fmt.Println(mine, theirs, mine-theirs)
}
