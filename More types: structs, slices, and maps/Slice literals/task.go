package main

import "fmt"

func main() {
	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q) // [2 3 5 7 11 13]

	r := []bool{true, false, true, true, false, true}
	fmt.Println(r) // [true false true true false true]

	// Slice of anonymous structs
	s := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(s) // [{2 true} {3 false} {5 true} {7 true} {11 false} {13 true}]
}

// Slices of anonymous structs ([]struct { ... }) is common for "table-driven tests,"
// where defining a standalone named struct type for a single test function isn't needed.

// For this, each struct holds test case name, inputs, and expected outputs,
// then loop over slice using t.Run() to execute each case as an isolated subtest.

// Ex: test IsEven(n int) bool inside math_test.go:

// func TestIsEven(t *testing.T) {
// 	tests := []struct{
// 		name string
// 		input int
// 		want bool
// 	}{
// 		{name: "positive even", input: 4, want: true},
// 		{name: "positive odd", input: 7, want: false},
// 		{name: "zero", input: 0, want: true},
// 		{name: "negative even", input: -2, want: true},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := IsEven(tt.input)
// 			if got != tt.want {
// 				t.Errorf("got: %v, want: %v", got, tt.want)
// 			}
// 		})
// 	}
// }
