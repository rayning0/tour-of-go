package main

import "fmt"

// Iterative Fibonacci function (returns closure)

func fibonacci() func() int {
	prev2, prev1 := 0, 1 // prev2 (2 before now), prev1 (1 before now)
	return func() int {
		ans := prev2 // save prev2 BEFORE it changes to prev1
		prev2, prev1 = prev1, prev1+prev2
		return ans
	}
}

func main() {
	f := fibonacci()
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", f())
	}
} // 0 1 1 2 3 5 8 13 21 34

// When f := fibonacci() runs, Go's escape analysis allocates closure (funcval) and captured variables (prev2 and prev1) once on the heap, and every later f() call updates those same 2 heap memory addresses in place without creating new allocations.

// Stack (main)                 Heap (allocated once when fibonacci() is called)
// ┌──────────────┐            ┌───────────────────────────┐
// │ f: 0xc00010 ─┼───────────►│ funcval struct            │
// └──────────────┘            │  ├─ fn: 0x48a200 ─────────┼──► Compiled closure code
//                             │  ├─ &prev2: 0xc00028 ─────┼──┐
//                             │  └─ &prev1: 0xc00030 ─────┼──┼──┐
//                             └───────────────────────────┘  │  │
//                                                            ▼  ▼
//                             ┌───────────────┐  ┌───────────────┐
//                             │ prev2: 0      │  │ prev1: 1      │
//                             │ (0xc00028)    │  │ (0xc00030)    │
//                             └───────────────┘  └───────────────┘

// Each call to f() does no heap allocations. It just dereferences 0xc00028 and 0xc00030 and overwrites their 8-byte integer values:
// • Before Call 1 (f := fibonacci()): 0xc00028 holds 0, 0xc00030 holds 1.
// • Call 1 (f()): Reads 0 into local stack variable res, writes 1 into 0xc00028, writes 1 into 0xc00030, returns 0.
// • Call 2 (f()): Reads 1 into res, writes 1 into 0xc00028, writes 2 into 0xc00030, returns 1.
// • Call 3 (f()): Reads 1 into res, writes 2 into 0xc00028, writes 3 into 0xc00030, returns 1.
// • res is never captured by the closure, so res stays on the stack during each f() call and disappears when f() returns.

// Recursive Fibonnaci function (returns closure)
func fib() func(int) int {
	cache := map[int]int{0: 0, 1: 1} // base cases

	var f func(int) int
	f = func(n int) int {
		if val, ok := cache[n]; ok {
			return val
		}
		cache[n] = f(n-1) + f(n-2)
		return cache[n]
	}
	return f
}

func main() {
	f := fib()
	for i := 0; i < 8; i++ {
		fmt.Printf("%d ", f(i))
	}
}

// --- Normal recursive function (no closure): ---
// func fib(n int) int {
// 	if n <= 1 {
// 		return n
// 	}

// 	return fib(n-1) + fib(n-2)
// }
