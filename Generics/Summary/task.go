// Generics solve problem of writing reusable, type-safe functions and data structures (like slices, maps, trees, or helper functions) without duplicating code for every type or sacrificing compile-time type safety with any (interface{}).

// "Use interfaces when different types share behavior (methods); use generics when you're writing the exact same logic for different data types (like slices, maps, or containers)."

// What Problem Generics Solve

// Before Go 1.18, if you wanted a function like Index(s, x) (which finds position of x in slice s), you only had 2 bad choices:

// 1. Duplicate code for every type: Write IndexInt(sint, x int), IndexString(sstring, x string), IndexFloat(sfloat64, x float64), etc.

// 2. Use `any` (interface{}) and lose type safety: Write Index(sany, x any),
// which forced runtime type assertions, allocated extra memory boxing values into interfaces,
// and let bugs slip past the compiler (like searching for a string inside an int slice).

// With generics, you write code ONCE with a type parameter.

package main

import (
	"cmp"
	"fmt"
)

// ============================================================================
// 1. TYPE CONSTRAINTS (Interfaces as Sets of Types)
// ============================================================================
// In Go, type constraints are declared as interfaces.
//   - The '|' operator creates a type union (allows any listed type).
//   - The '~' (tilde) operator means "underlying type": ~int64 matches both
//     plain int64 AND custom defined types like `type UserID int64`.
type Addable interface { // <--- "Addable" is a made up type. Add any types you want
	~int | ~int64 | ~float64 | string
}

func Sum[T Addable](s []T) T {
	var total T
	for _, x := range s {
		total += x
	}
	return total
}

// Go's built-in cmp package has cmp.Ordered, which includes all types that
// support <, <=, >, >=, and + (all integers, floats, and strings):
func Sum2[T cmp.Ordered](s []T) T {
	var total T
	for _, x := range s {
		total += x
	}
	return total
}

// Either Sum() or Sum2() works:
// fmt.Println(Sum([]int{1, 2, 3}))              // 6
// fmt.Println(Sum([]float64{1.5, 2.5}))         // 4
// fmt.Println(Sum([]string{"Go", " ", "1.27"})) // Go 1.27

// ============================================================================
// 2. GENERIC FUNCTION WITH BUILT-IN 'comparable' CONSTRAINT
// ============================================================================
// From: Tour of Go (Generics 1) & Go by Example
//   - [T comparable] declares a type parameter T constrained by 'comparable'.
//   - 'comparable' is a predeclared constraint allowing types that support == and !=
//     (booleans, numbers, strings, pointers, structs/arrays of comparable fields).
//   - Slices, maps, and functions are NOT comparable, so they cannot be passed as T.
//     (while s (or []T) is slice of T, T may NOT be a slice!)
func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

// ============================================================================
// 3. GENERIC FUNCTION WITH MULTIPLE TYPE PARAMETERS & CUSTOM CONSTRAINT
// ============================================================================
// From: Go Tutorial (Getting started with generics)
// - K must be 'comparable' because Go requires all map keys to support == and !=.
// - V uses our custom 'Addable' constraint so '+=' works on every allowed type.
func SumNumbers[K comparable, V Addable](m map[K]V) V {
	var total V // Zero value of V (0 for ints, 0.0 for floats)
	for _, v := range m {
		total += v
	}
	return total
}

// ============================================================================
// 4. GENERIC FUNCTION WITH 'any' CONSTRAINT (Higher-Order Transform)
// ============================================================================
// Map transforms a slice of type T into a slice of type U using function f.
// What's special here:
//   - 2 independent type parameters [T, U any]: the input slice ([]T) and output
//     slice ([]U) can be completely different types (e.g., []int -> []string).
//   - 'any' (alias for interface{}) imposes NO constraints because Map never
//     compares (==) or adds (+) elements. It just passes them into f(x).
//   - Go infers BOTH T and U automatically when you call Map(nums, converterFunc).
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, x := range s {
		out = append(out, f(x))
	}
	return out
}

// ============================================================================
// 5. GENERIC TYPES & METHODS (Data Structures)
// ============================================================================
// From: Tour of Go (Generics 2) & Go by Example
//   - Generic types must declare type parameters in brackets: List[T any].
//   - Unlike generic functions, generic types CANNOT infer T on instantiation. You
//     must write Stack[string]{} or List[int]{} explicitly.

// Reusable LIFO stack holding elements of any type T.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Before Go 1.27, methods on structs could ONLY use struct's type parameter [T],
// NOT introduce their own new type parameter like [U any].
// Now a Stack[int] can transform its items into a []string via Map[string](...).
func (s *Stack[T]) Map[U any](f func(T) U) []U {
	out := make([]U, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, f(v))
	}
	return out
}

type List[T any] struct {
	head, tail *node[T]
}

type node[T any] struct {
	next *node[T]
	val  T
}

// Methods on generic types must repeat the type parameter in the receiver
// (e.g., *List[T], NOT *List), though you omit the constraint ('any').
func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &node[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &node[T]{val: v}
		lst.tail = lst.tail.next
	}
}

func (lst *List[T]) AllElements() []T {
	var elems []T
	for e := lst.head; e != nil; e = e.next {
		elems = append(elems, e.val)
	}
	return elems
}

// ============================================================================
// 6. GENERIC TYPE ALIAS (Go 1.24+)
// ============================================================================
// From: Devhints Go Cheatsheet
// - Type aliases (=) can carry type parameters.
// - Uses struct{} (0 bytes) as map value for a memory-efficient Set.

// Go's version of a Set! We only care about keys. All its values are empty Structs.
type Set[T comparable] = map[T]struct{}

func main() {
	// --- Type Inference vs. Explicit Type Arguments ---
	ints := []int{10, 20, 15, -10}
	// Compiler infers T = int from the arguments (preferred style):
	fmt.Println("Index inferred:", Index(ints, 15)) // Index inferred: 2

	// Explicit type argument (only needed when T cannot be inferred from inputs):
	fmt.Println("Index explicit:", Index[string]([]string{"foo", "bar", "zoo"}, "zoo")) // Index explicit: 2

	// --- Custom Constraint + '~' Underlying Type ---
	type Score int64
	scores := map[string]Score{"alice": 95, "bob": 88}
	// Works even though Score is a named type, thanks to '~int64' in Number:
	fmt.Println("SumNumbers:", SumNumbers(scores)) // SumNumbers: 183

	// --- Generic Map Function ---
	doubled := Map([]int{1, 2, 3}, func(n int) int { return n * 2 })
	fmt.Println("Mapped:", doubled) // Mapped: [2 4 6]

	// --- Generic Struct (Explicit Type Required) ---
	lst := List[int]{}
	lst.Push(10)
	lst.Push(20)
	fmt.Println("Generic List:", lst.AllElements()) // Generic List: [10 20]

	// Generic type + Generic method (transforms Stack[int] -> []string)
	st := Stack[int]{}
	st.Push(1)
	st.Push(2)
	labels := st.Map(func(n int) string { return fmt.Sprintf("#%d", n) })
	fmt.Println(labels) // [#1 #2]

	// --- Generic Type Alias ---
	// This is Go's version of Set. We only care about keys. All values are empty Structs.
	seen := Set[string]{"go": {}, "stop": {}}
	_, exists := seen["go"]
	fmt.Println("Set contains 'go':", exists) // Set contains 'go': true
}

// Interview Tip: Memorize the 3 main built-in constraints in Go:
// 1. any: No operators (just assign, store, or pass).
// 2. comparable: Supports == and != (required for map keys).
// 3. cmp.Ordered: Supports <, <=, >, >=, and + (integers, floats, and strings).

// • Functions infer types; types do not: You can call Index(ints, 15) without [int], but you must instantiate generic structs with explicit types (List[int]{}).
// • comparable vs. any: Use any when values are just stored or passed around (List[T any]); use comparable whenever you need ==, !=, or map keys (map[K]V).
// • ~T (approximation constraint): Always put ~ in front of primitive constraints (~int | ~float64) so callers who define custom types like type UserID int aren't locked out.
// • Standard library generics: Go's standard library already includes generic helpers in the slices, maps, and cmp packages (slices.Index, slices.Contains, slices.Sort, cmp.Ordered) so you don't reinvent them in production.
