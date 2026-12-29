Stack vs Heap: What Actually Happens in Physical Memory and CPU Registers
https://dev.to/syed_anzar/stack-vs-heap-what-actually-happens-in-physical-memory-and-cpu-registers-30j8

package main

import (
	"fmt"
	"time"
)

func say(s string) {
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Print(s + " ")
	}
}

func main() {
	go say("world")
	say("hello")

	// Goroutine for anonymous function:
	// go func(msg string) {
	//     fmt.Println(msg)
	// }("going")
}

// OUTPUT (non-deterministic):
// world hello hello world world hello hello world world hello

A goroutine is a lightweight user-space execution unit represented in memory by a "runtime.g" struct and a dynamically sized, contiguous stack (starting at 2 KB).

Unlike OS threads—which require heavy kernel context switches and fixed 1–8 MB stacks, goroutines live entirely in Go's heap/runtime memory and are managed by Go's user-space scheduler (GMP).

+-----------------------------------------------------------------------+

|                       HIGH MEMORY ADDRESSES                           |
|                                                                       |
|  +-----------------------+  +-----------------------+  +-----------+  |
|  |     Goroutine G1      |  |     Goroutine G2      |  |    G3     |  |
|  |   Private Stack (2KB) |  |   Private Stack (4KB) |  |   (2KB)   |  |
|  +-----------------------+  +-----------------------+  +-----------+  |
|  |  Frame: main()        |  |  Frame: worker()      |  | Frame:... |  |
|  |   - local var x = 10  |  |   - ptr -> [Obj A] ---|--+           |  |
|  |   - ptr -> [Obj B] ---|--|--+                    |  |     |     |  |
|  +-----------------------+  |  |                    |  |     v     |  |
|  |  Frame: helper()      |  +--|--------------------+  |  (Grows   |  |
|  |   - local var y = 20  |     |   (Grows downward) |  | downward) |  |
|  +-----------------------+     |          v         |  +-----------+  |
|            |                   |                    |                 |
|            v (Grows downward)  |                    |                 |
|                                |                    |                 |
|            ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ | ~ ~ ~ ~ ~ ~ ~ ~ ~ ~| ~ ~ ~ ~ ~       |
|                     (Unallocated Virtual Space)     |                 |
|            ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ | ~ ~ ~ ~ ~ ~ ~ ~ ~ ~| ~ ~ ~ ~ ~       |
|                                |                    |                 |
|  +-----------------------------|--------------------|--------------+  |
|  |                        SHARED HEAP                              |  |
|  |              (Managed by Go Allocator & GC)                     |  |
|  |                             |                    |              |  |
|  |       +---------------------+   +----------------+              |  |
|  |       v                         v                               |  |
|  |  +------------+           +------------+                        |  |
|  |  |  [Obj B]   |           |  [Obj A]   |   +----------------+   |  |
|  |  | &User{...} |           | []int{...} |   | Shared Channel |   |  |
|  |  +------------+           +------------+   +----------------+   |  |
|  |                                                                 |  |
|  |                         ^ (Grows upward)                        |  |
|  +-----------------------------------------------------------------+  |
|                                                                       |
|                       LOW MEMORY ADDRESSES                            |
+-----------------------------------------------------------------------+

• Private Stacks at the Top: Each goroutine (G1, G2, G3) gets its own isolated stack starting at 2 KB. Function calls push new frames downward, and returning pops them off instantly without touching the garbage collector.

• Shared Heap at the Bottom: All goroutines read and write to the same heap. Any data that outlives a function call (like &User{...}) or is shared across goroutines (like channels or shared structs) lives here.

• One-Way Pointers (Stack → Heap): Pointers on a goroutine's stack can safely point down to objects on the heap (ptr -> [Obj A]). However, pointers never point from the heap to a stack—or from one goroutine's stack to another—because a stack can be copied to a brand-new address when it grows.

Every goroutine gets its own private, dynamically sized stack starting at 2 KB, while all goroutines share a single, garbage-collected heap.

The Go runtime and compiler manage memory across these two regions to keep concurrency lightweight and fast:

1. Goroutine Stacks (Private & Fast)

• Starts tiny and grows on demand. Unlike OS threads that reserve a fixed 1–2 MB stack, a goroutine starts with just 2 KB. If it runs out of space, the runtime allocates a new, larger contiguous stack (typically double the size) and copies the existing frames over.
• Stores local, short-lived data. Function parameters, return addresses, and local variables that do not outlive their function call live here.
• Zero GC overhead. Memory is reclaimed automatically by moving the stack pointer when a function returns, so the garbage collector never has to clean up stack variables.
• No cross-goroutine sharing. Because a goroutine's stack can be reallocated and moved to a new memory address when it grows, one goroutine cannot hold a pointer to another goroutine's stack.

2. The Shared Heap (Global & Garbage-Collected)

• Shared across the entire process. Any data that needs to be shared between goroutines, or live longer than the function that created it, is placed on the heap.
• Managed by Garbage Collector. Because heap lifetimes aren't tied to function calls, Go runs a concurrent mark-and-sweep garbage collector to find unreachable objects and free them.
• More expensive to allocate. Allocating on the heap requires finding free spans via Go's allocator (mcache -> mcentral -> mheap) and adds work for the garbage collector later.

+-------------------------------------------------------------------+

| GOROUTINE 1 PRIVATE STACK (2 KB+)    | SHARED PROCESS HEAP (GC)   |
+--------------------------------------+----------------------------+

| - Function call frames               | - runtime.g struct (~400B) |
| - Local variables that do not escape | - The 2 KB stack backing   |
| - Function arguments & return values |   memory itself!           |
| - Pointers pointing --->-------------+-> Escaped local variables  |
|                                      | - Shared structs, maps,    |
|                                      |   slices, channels         |
+--------------------------------------+----------------------------+


Feature				Goroutine Stack										Shared Heap

Ownership			Private to each 1 goroutine							Shared by all goroutines in the process
Initial / Max Size	Starts at 2 KB; grows up to 1 GB (64-bit)			Grows dynamically up to available system RAM
Cleanup				Instant (function return pops the frame)			Concurrent Garbage Collector (GC)
Allocation Speed	Extremely fast (move a stack pointer)				Slower (allocator lookup + GC tracking)
Lifespan			Tied strictly to function call frame (LIFO) 		Lives till no pointers reference it and GC sweeps it.
Synchronization		None (only 1 goroutine ever touches its own stack).	Needs locks, atomics, or channels if accessed concurrently.


How Go Decides: Escape Analysis

You do not manually choose between stack + heap in Go; compiler decides at compile time using escape analysis:

• Stays on stack: The compiler can prove a variable is never referenced after its function returns.
	• Local variables whose lifetime ends with the function: Primitive values (int, bool), fixed-size arrays, and structs that never leave the function.
	• Function call state: Return addresses, parameters, and local pointers.

• Escapes to shared heap: A variable "escapes" if:
	• You return pointer to a local variable (return &x).
	• It is captured by a closure that outlives the function (go func()).
	• Pointer sent over a channel or stored in a global variable/slice/map that outlives the scope.
	• Storing values in an interface{} / any when the compiler cannot prove the type statically.
	• Too large to fit cleanly on the stack or its size is not known at compile time (e.g., make([]int, n)).

You can inspect these decisions directly by running:

go build -gcflags="-m" main.go

