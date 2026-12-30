//go:build ignore

Concurrency: breaking up 1 process into independent components + specifying how these components safely share data.

Most languages do concurrency via a library using OS threads that share data by attempting to acquire locks.
Go is different. Its concurrency model is based on Communicating Sequential Processes (CSP): Concurrent programs are independent execution units PASSING MESSAGES OVER CHANNELS rather than locking shared memory.

Concurrency does NOT automatically make code faster. Amdahl's Law: max speed improvement of a task is limited by the part that can't be sped up or done simultaneously. If 50% of job is parallel tasks, infinite cores can speed a job up to 2x max. If 75% is parallel, can speed up to 4x max.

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

Goroutine: a lightweight user-space execution unit represented in memory by a "runtime.g" struct and a dynamically sized, contiguous stack (starting at 2 KB).

Unlike OS threads, which require heavy kernel context switches and fixed 1–8 MB stacks, goroutines live entirely in Go's heap/runtime memory and are managed by Go's user-space scheduler (GMP).

The Go scheduler multiplexes thousands (M) of lightweight goroutines (independently executing functions) onto N OS threads using G-M-P model (Goroutine, Machine, Logical Processor). Go does not replace OS threads; it runs many goroutines on a smaller pool of OS threads.

Component   Name        What It Is                  Key Details

G           Goroutine   Your lightweight task       Starts with a tiny 2 KB stack (compared to ~1–8 MB for an OS thread) that grows dynamically, plus its own instruction pointer and state.
M           Machine     Actual OS Thread            Managed by OS kernel. An M is what actually executes code on a physical CPU core.
P           Processor   Logical execution context   Holds a Local Run Queue (LRQ) of runnable goroutines. The number of Ps = GOMAXPROCS (# of CPU cores).

When a goroutine blocks (blocking system call on channel, mutex, network I/O), the run-time automatically moves other goroutines on the same OS thread to a different, runnable thread so they won’t be blocked.

A new goroutine is given a few kilobytes. When not enough, the run-time grows (and shrinks) memory for storing the stack automatically, letting many goroutines live in a modest amount of memory. The CPU overhead averages about 3 cheap instructions per function call. It is practical to create hundreds of thousands of goroutines in the same address space. If goroutines were just threads, system resources would run out at a much smaller number.

Max # of goroutines that may run in parallel = GOMAXPROCS (# of available CPU cores = 10 on my Mac) while # that can exist concurrently is limited by available memory, hundreds of thousands or millions.
____________________________________

Attribute               Process                             OS Thread                                           Goroutine

Definition              Independent program in execution    Smallest unit of execution                          Lightweight user-space task scheduled by Go runtime
                        (resource container)                scheduled by the OS kernel

Memory                  Isolated virtual address space      Shares process Code, Data, + Heap;                  Shares process Code, Data, Heap, + underlying OS threads; private Stack
                        (Code, Data, Heap, Stack)           private Stack

Initial Stack Size      ~1–8 MB (full virtual address space)512 KB (macOS) – 8 MB (Linux) fixed upfront         2 KB dynamic (grows/shrinks up to 1 GB)

Scheduled By            OS Kernel (Preemptive)              OS Kernel (Preemptive)                              Go Runtime GMP Scheduler (M:N user-space)

Context Switch Cost     Expensive (~1–5 µs; kernel          Moderate (~1–2 µs; kernel trap                      Ultra-Fast (~100–200 ns; user-space, saves only few registers, no kernel trap)
                        trap + flushes TLB/memory map)      + full register save)

Communication           IPC (sockets, pipes, shared memory) Shared memory + locks (mutex, semaphores)           Channels (CSP message passing) or sync.Mutex

Fault Isolation         High: 1 process crash does not      Low: Unhandled crash in 1 thread kills the          Low: Unrecovered crash (panic) in 1 goroutine kills whole process!
                        crash other processes               whole process. Since shared memory may be           Go runtime exits whole OS process. All healthy goroutines
                                                            corrupted, OS kills whole parent process,           in all OS threads in that 1 process die.
                                                            with all threads in it!

Creation/Termination    Heavy/Slow (us to ms). Heavy OS     Medium (10s of us). Kernel call +                   Very Low (hundreds of ns; user-space struct)
                        setup                               stack allocation

Scalability             Hundreds to low thousands per PC    Thousands per process (limited by RAM/OS limits)    Hundreds of thousands to millions per process

• Process: Owns the house (isolated memory + OS resources).
• OS Thread: Worker hired by the OS (kernel-scheduled, fixed 512 KB–8 MB stack, guard page).
• Goroutine: Task managed by Go runtime (2 KB growing stack, no guard page, multiplexed M:N onto OS threads).

"A process is an isolated resource container with its own memory space. An OS thread runs inside a process, shares its heap and globals, and is scheduled by the OS kernel with a fixed ~1–8 MB stack. A Go goroutine is a lightweight user-space task starting at just 2 KB, multiplexed M:N onto OS threads by Go's runtime scheduler for fast ~100 ns context switches and CSP channel communication."

+-------------------------------------------------------------------+

|                        Go Process (User Space)                    |
|                                                                   |
|   [ M1 (OS Thread) ]               [ M2 (OS Thread) ]             |
|          |                                |                       |
|      (binds to)                       (binds to)                  |
|          ↓                                ↓                       |
|   +--------------+                 +--------------+               |
|   |      P1      |                 |      P2      |               |
|   | +----------+ |                 | +----------+ |               |
|   | | Running: | |                 | | Running: | |               |
|   | |   [G1]   | |                 | |   [G4]   | |               |
|   | +----------+ |                 | +----------+ |               |
|   | Local Queue: |                 | Local Queue: |               |
|   |  [G2] -> [G3]|                 |  [G5] -> [G6]|               |
|   +--------------+                 +--------------+               |
|          ^                                ^                       |
|          +---- (Work Stealing if empty) --+                       |
|                                                                   |
|   Global Run Queue (GRQ): [G7] -> [G8]  (Overflow / New tasks)    |
+-------------------------------------------------------------------+

           |                                |
+----------|--------------------------------|-----------------------+

|          ↓                                ↓         OS Kernel     |
|     [ CPU Core 1 ]                   [ CPU Core 2 ]               |
+-------------------------------------------------------------------+

1. Binding: To run Go code, an M (OS thread) must acquire a P (logical processor). The M then pulls a G from that P's Local Run Queue and executes it.

2. User-Space Switching: When G1 blocks on a channel, mutex, or network I/O (via Go's netpoller), the Go runtime parks G1 in memory and immediately swaps G2 onto the same M, all in user space in ~100–200 nanoseconds, without asking the OS kernel to switch threads.

3. Handling Blocking Syscalls: If G1 makes a blocking OS system call (like synchronous file I/O), M1 blocks along with it. To keep the CPU busy, the Go runtime detaches P1 from M1 and hands P1 to another idle OS thread (M3), which immediately keeps running G2 and G3.

4. Work Stealing: If P1 finishes all goroutines in its Local Run Queue and the Global Run Queue is empty, it randomly picks another processor (P2) and steals half of P2 queued goroutines so no CPU core sits idle.

+-----------------------------------------------------------------------------+

|                          Go Process (User Space)                            |
|                                                                             |
|  [ M1 (OS Thread) ]  <--- (1) M1 blocks on syscall; P1 detaches!            |
|          :                                                                  |
|          : (detached)                                                       |
|          v                                                                  |
|   [ M2 (OS Thread) ] <=== (2) P1 hands off to M2 (ONLY 1 active M per P)    |
|          |                                                                  |
|      (binds to)                                                             |
|          ↓                                                                  |
|   +------------------------------------+                                    |
|   |                 P1                 |                                    |
|   |  +------------------------------+  |                                    |
|   |  | Active on M2:  [G1]          |  |                                    |
|   |  +------------------------------+  |                                    |
|   |  | Multiplexed over time on M2: |  |  <-- Many Gs share 1 M sequentially|
|   |  |  [G2] -> [G3] -> [G4]        |  |                                    |
|   |  +------------------------------+  |                                    |
|   +------------------------------------+                                    |
|          ^                                                                  |
|          +--------- (Work Stealing) ---------+                              |
|                                              |                              |
|                                       +--------------+                      |
|                                       |      P2      | <--- [ M3 (Thread) ] |
|                                       | Active: [G5] |                      |
|                                       | Queue:  [G6] |                      |
|                                       +--------------+                      |
|                                                                             |
|   Global Run Queue (GRQ): [G7] -> [G8]                                      |
+-----------------------------------------------------------------------------+

           |                                      |
+----------|--------------------------------------|---------------------------+

|          ↓                                      ↓             OS Kernel     |
|     [ CPU Core 1 ]                         [ CPU Core 2 ]                   |
+-----------------------------------------------------------------------------+


1. Can multiple goroutines (G) run on 1 OS thread (M)? Yes, sequentially (multiplexed over time).
An M executes 1 G at a time, and when that G pauses/gets preempted, the same M immediately swaps in the next G from P's queue.

2. Can multiple OS threads (M) be linked to 1 P at same time? NO! A P can only be bound to 1 active M at any instant.
This strict 1:1 rule between an active M and P is what lets M pull from P's queue and allocate memory without mutex locks.
However, if M1 blocks on a syscall, P1 detaches from M1 and hands off to a new thread M2, so over time, multiple Ms can take turns holding P1.

Key Cardinality Rules

• G to M (Many-to-1 over time): Thousands of Gs take turns running on 1 M via rapid user-space context switches.
• M to P (ONLY 1-to-1 while executing Go code): 1 P has at most 1 M attached at a time. When M1 gets stuck in a blocking OS
syscall (like disk I/O), P1 leaves M1 behind and binds to M2 so G1–G4 never stall.
• Total Ms vs. Ps: You can have more Ms than Ps in the process (for example, M1 sitting blocked in a syscall while M2 and M3 actively
hold P1 and P2), but only len(P) threads can execute Go code simultaneously.

When M1 finishes its blocking syscall, it tries to reacquire a P to resume running its goroutine (G0), and if none are free,
it parks G0 on the Global Run Queue and puts itself to sleep.

Since M1 may not run Go user code without holding a P, Go runtime puts M1 through a strict 3-step fallback sequence:

• Rule: No P = no running Go code.
• Fast path: Reclaim old P or steal any idle P → keep running G0 immediately.
• Slow path: All Ps busy → M1 parks G0 on Global Run Queue and put M1 to sleep in the idle M pool for reuse later.

____________________________________

Stack vs Heap: What Actually Happens in Physical Memory and CPU Registers
https://dev.to/syed_anzar/stack-vs-heap-what-actually-happens-in-physical-memory-and-cpu-registers-30j8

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


Feature             Goroutine Stack                                     Shared Heap

Ownership           Private to each 1 goroutine                         Shared by all goroutines in the process
Initial / Max Size  Starts at 2 KB; grows up to 1 GB (64-bit)           Grows dynamically up to available system RAM
Cleanup             Instant (function return pops the frame)            Concurrent Garbage Collector (GC)
Allocation Speed    Extremely fast (move a stack pointer)               Slower (allocator lookup + GC tracking)
Lifespan            Tied strictly to function call frame (LIFO)         Lives till no pointers reference it and GC sweeps it.
Synchronization     None (only 1 goroutine ever touches its own stack). Needs locks, atomics, or channels if accessed concurrently.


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

____________________________________
Demystifying Go Mutex: How Synchronization Works Under the Hood
https://dev.to/medunes/demystifying-go-mutex-how-synchronization-works-under-the-hood-1ken
A Mutex does NOT work by telling hardware to protect a region of memory. The CPU has no idea what a mutex is.

2-Phase Strategy
Go mutex is for high performance. It assumes locks usually not held by another goroutine. It uses a "spin-then-park" approach.

Phase 1: Fast Path (Atomic Optimism)
When a goroutine calls m.Lock(), it first tries the fast path.

1. It uses an atomic CPU instruction, like Compare-And-Swap (CAS).
2. This instruction does 1 atomic thing: "Check the mutex's state variable in memory. If it's 0 (unlocked), set it to 1 (locked) and tell me I succeeded."
3. If it succeeds, the goroutine has acquired the lock in just a few nanosecs without any help from the OS kernel. It continues executing.

If lock is already held, the CAS fails. But the goroutine does not give up immediately. If in "Normal Mode", goroutine "spins" a very short time (120 ns for Apple Silicon CPU), retrying the atomic CAS in a tight loop. This is optimistic bet the lock will be released very soon, avoiding much higher cost of using the Go scheduler.

Phase 2: Slow Path (A Little Nap)
If spinning a few cycles does not work, the goroutine leaves fast path and takes slow path.

1. It adds itself to a wait queue specific to that mutex.
2. It calls into the Go scheduler, which parks the goroutine.
3. "Parking" means the goroutine is put to sleep, removed from runnable queue and will not consume any CPU time till it is woken up. The OS thread is now free to run a different, ready-to-go goroutine.

This is far more efficient than the goroutine just "skipping its round" and trying again later. It yields the CPU completely.

---------------------------

Analogy: 1 Bathroom Key
Think of the protected code as a public bathroom that can only hold 1 person.

The Mutex is the 1 key to the bathroom.
Fast Path: You walk up and door is open. You take the key, go in, and lock it.
Slow Path: You arrive and the door is locked. You do not just walk away and come back randomly. You form an orderly queue and wait. When person inside leaves, they give the key directly to the first person in line.

---------------------------

2 main types of queues used to move goroutines through a sync.Mutex:

Queue Type                            What It Holds                           Purpose
1. Runnable Queues:                   Goroutines ready to run on CPU.         Feeds ready goroutines onto OS threads so they can run code or try locking the mutex.

2. Mutex Wait Queue (FIFO per mutex): Goroutines parked/asleep on that mutex. Holds blocked goroutines off CPU in order till the lock holder calls Unlock().

---------------------------

Step-by-Step Walkthrough (Multiple Goroutines)

If G1, G2, G3, and G4 all want to lock mutex and run protected code (x++):

1. G1 grabs the lock (Fast Path). The scheduler pulls G1 from Runnable Queue. G1 calls m.Lock(), flips lock state from 0 to 1 via an atomic CPU instruction (CAS), and starts running x++.

2. G2 fails, spins, and parks (Slow Path). G2 gets CPU time and calls m.Lock(), but sees lock is already 1. After a brief spin hoping G1 finishes quickly, G2 gives up, joins Mutex Wait Queue, and goes to sleep (gopark), freeing its OS thread.

3. G3 and G4 also park. G3 and G4 run before G1 finishes, fail the lock check, and line up behind G2 in Mutex Wait Queue.

4. G1 unlocks and wakes G2. G1 finishes x++ and calls m.Unlock(), setting lock back to 0. Seeing waiters in line, G1 signals Go runtime to pop G2 from Mutex Wait Queue and place it back into a Runnable Queue (goready).

5. G2 runs next. When scheduler picks G2 from Runnable Queue, G2 acquires lock, runs x++, calls m.Unlock(), and wakes G3, repeating cycle until queue is empty. (Note: If a newly arriving goroutine like G5 happens to be on a CPU right when G1 unlocks, G5 can STEAL the lock in Normal Mode unless G2 has waited > 1ms, which triggers Starvation Mode for strict FIFO handoff.)

---------------------------

Normal Mode favors throughput by letting newly arriving goroutines "cut in line," while
Starvation Mode enforces strict FIFO fairness by handing the lock directly to the oldest waiter.

In sync.Mutex, the wait queue is always ordered FIFO, but how a woken goroutine gets the lock changes completely depending on the mode.

Feature            Normal Mode (Default)                                                        Starvation Mode (> 1 ms Wait)

Queue Fairness     Unfair (Skipping allowed): Newcomers can steal lock from woken waiters.      Strictly Fair (FIFO): No cutting in line; waiters get lock in exact queue order.

Lock Handoff       Indirect: Unlock() frees lock + wakes G2, who must race newcomers for it.    Direct: Unlock() passes ownership straight to G2 at head of the wait queue.

Spinning           Enabled: Newcomers spin briefly on the CPU to grab the lock fast.            Disabled: Newcomers skip spinning and go straight to back of wait queue.

Primary Goal       High Throughput: Avoids waiting for context switches when CPUs already hot.  Bounded Tail Latency: Stops parked goroutine from starving indefinitely.
