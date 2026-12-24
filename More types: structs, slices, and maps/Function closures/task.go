// Also: https://gobyexample.com/closures
package main

import "fmt"

// Closure: function value that refers to variables OUTSIDE its body.
// The closure (function) may access and assign to these outside variables.
// It remembers ("is bound to") those variables.
// A closure is any function (named or anonymous) that captures + remembers variables from its
// surrounding lexical scope, even AFTER that outer scope finishes running.

// In Go, closures are ALWAYS anonymous functions, those defined with NO NAMES.
// Go forbids declaring named functions inside another function (func outer() { func inner() {} } won't compile).

func adder() func(int) int {
	sum := 0 // compiler moves sum to heap to remember it after adder() ends

	// adder() returns this closure.
	// Each closure remembers its own "sum" variable after adder() exits.
	return func(x int) int {
		sum += x
		return sum
	}
}

// *** Rate Limiter/Counter ***
func newRateLimiter(maxRequests int) func() bool {
	count := 0 // compiler moves count to heap to remember it after newRateLimiter() ends
	return func() bool {
		count++
		if count >= maxRequests {
			return true
		}

		return false
	}
}

func main() {
	pos, neg := adder(), adder()
	for i := 0; i < 4; i++ {
		fmt.Println(
			pos(i),    // +i to sum each loop
			neg(-2*i), // -2*i from sum each loop
		)
	}
	// 0 0
	// 1 -2
	// 3 -6
	// 6 -12

	// userA and userB = inner anonymous function (closure), not newRateLimiter.
	// When run user(), Go runs closure, which increments counter.
	userA := newRateLimiter(2)
	userB := newRateLimiter(3)

	for i := 0; i < 3; i++ {
		if userA() {
			fmt.Printf("userA request #%d >= rate limit of 2\n", i+1)
		} else {
			fmt.Printf("userA request #%d < rate limit of 2\n", i+1)
		}

		if userB() {
			fmt.Printf("userB request #%d >= rate limit of 3\n", i+1)
		} else {
			fmt.Printf("userB request #%d < rate limit of 3\n", i+1)
		}
	}
	// userA request #1 < rate limit of 2
	// userB request #1 < rate limit of 3

	// userA request #2 >= rate limit of 2
	// userB request #2 < rate limit of 3

	// userA request #3 >= rate limit of 2
	// userB request #3 >= rate limit of 3
}

// In memory, a closure is represented as a small heap-allocated funcval struct
// containing a pointer to the compiled function code, followed by pointers to
// any captured outer variables, which Go's compiler automatically moves from the
// stack to heap during escape analysis, so they outlive the outer function.

// • Escaping closure (returned or sent to a goroutine) → compiler moves captured
// variables to heap and wraps them with a code pointer in a funcval struct.
// • Non-escaping closure (used locally inside same function) → stays on the
// stack with zero heap overhead.

// Stack (caller)                  Heap
// ┌──────────────┐               ┌─────────────────────────┐
// │ c: 0xc00010 ─┼──────────────►│ funcval struct          │
// └──────────────┘               │  ├─ fn: 0x48a200 ───────┼──► Compiled machine code
//                                │  └─ &count: 0xc00028 ───┼──┐
//                                └─────────────────────────┘  │
//                                                             ▼
//                                ┌─────────────────────────┐
//                                │ count: 0  (0xc00028)    │
//                                └─────────────────────────┘
