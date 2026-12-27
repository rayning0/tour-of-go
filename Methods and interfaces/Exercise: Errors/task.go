package main

import (
	"fmt"
)

type ErrNegativeSqrt float64

// %g is formatting verb for floating-point numbers (float32, float64) and complex
// numbers that picks most compact representation between regular decimal (%f)
// and scientific notation (%e). It also strips unnecessary trailing zeros.
func (e ErrNegativeSqrt) Error() string {
	return fmt.Sprintf("cannot Sqrt negative number: %g", e)
}

func Sqrt(f float64) (float64, error) {
	if f < 0 {
		return f, ErrNegativeSqrt(f)
	}

	z := f
	for range 10 {
		z -= (z*z - f) / (2 * z)
	}
	return z, nil
}

func main() {
	for _, n := range []float64{2, -2} {
		if val, err := Sqrt(n); err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(val)
		}
	}

	// fmt.Println(Sqrt(2))  <-- output: 1.414213562373095 <nil>
	// fmt.Println(Sqrt(-2)) <-- output: -2 cannot Sqrt negative number: -2
}

// Nicer output:
// 1.4142135623730951
// cannot Sqrt negative number: -2
