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

The Go scheduler uses M:N scheduling to multiplex M lightweight goroutines onto N OS threads using the G-M-P model (Goroutine, Machine, Logical Processor). Go does not replace OS threads; it runs many goroutines on a smaller pool of OS threads.

Component   Name        What It Is                  Key Details

G           Goroutine   Your lightweight task       Starts with a tiny 2 KB stack (compared to ~1–8 MB for an OS thread) that grows dynamically, plus its own instruction pointer + state.
M           Machine     Actual OS Thread            Managed by OS kernel. An M is what actually executes code on a physical CPU core.
P           Processor   Logical execution context   Holds a Local Run Queue (LRQ) of runnable goroutines. # of Ps = GOMAXPROCS (# of CPU cores).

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
|   |      LRQ:    |                 |      LRQ:    |               |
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

1. Binding: To run Go code, an M (OS thread) must acquire a P (logical processor). The M then pulls a G from that P's "Local Run Queue" and executes it.

2. User-Space Switching: When G1 blocks on a channel, mutex, or network I/O (via Go's netpoller), the Go runtime parks G1 in memory and immediately swaps G2 onto the same M, all in user space in ~100–200 nanoseconds, without asking the OS kernel to switch threads.

3. Handling Blocking Syscalls (P Handoff): If G1 makes a blocking OS syscall (like disk I/O), M1 freezes.
To keep queued goroutines (G2, G3) running, Go detaches P1 (along with its entire LRQ) from M1 and binds P1 to an idle or new OS thread (M3). No goroutines are moved between queues. P1 simply switches which M executes it.

4. Work Stealing: If P1 finishes all goroutines in its Local Run Queue and the "Global Run Queue" is empty, it randomly picks another processor (P2) and steals half of P2 queued goroutines so no CPU core sits idle.

<Queues Used by Go Scheduler>

Queue Type                  Where It Lives        Purpose
1. runnext (1-slot cache)   Inside each P         Fast-path slot for the very next goroutine to run (great for CPU cache locality).
2. Local Run Queue (LRQ)    Inside each P         Holds up to 256 runnable Gs for that P (no locks needed).
3. Global Run Queue (GRQ)   Shared Runtime        Overflow queue for excess Gs (>256) and Gs returning from syscalls when all Ps are busy.
4. Wait Queues (sudog)      Channel / Mutex       Holds parked (sleeping) Gs off CPU till a channel op/lock wakes them (goready).

- Each P (not M) owns a Local Run Queue (LRQ) holding runnable goroutines assigned to that logical processor.
- The Global Run Queue (GRQ) holds overflow goroutines (>256) and goroutines waking from syscalls when all Ps are busy.

- P Handoff vs. Work Stealing:
  * P Handoff: When M1 blocks on an OS syscall, Go detaches P1 (with its LRQ intact) and hands P1 to another OS thread (M3) so queued goroutines aren't stalled.
  * Work Stealing: When P1's LRQ and the GRQ are empty, P1 steals half of the goroutines from another processor's (P2's) LRQ so no CPU core sits idle.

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
<How Multiple Goroutines Share M (OS Threads) & P (Logical Processors)>

Whether you synchronize with channels or sync.Mutex, the Go runtime uses the same user-space scheduler
lifecycle (runqueues, gopark, and goready) to multiplex goroutines onto OS threads.

---------------------------
<Analogy: Restaurant Kitchen Pass (GMP)>

- Physical CPU Cores = Kitchen burners
- M (OS Thread)      = Chefs cooking at the burners
- P (Processor)      = Ticket rail (Local Run Queue) + prep station (mcache)
- G (Goroutine)      = Order tickets

A chef (M) needs a ticket rail (P) to cook orders (G). If an order hits a slow blocking syscall,
the chef hands the ticket rail to another chef so the remaining orders keep cooking without delay.
---------------------------
<Fast Path vs. Slow Path (Goroutine Scheduling)>

Phase 1: Fast Path (Lock-Free User-Space Switching, ~100–200 ns)
1. Spawning (`go fn()`): New G is placed in P `runnext` slot (bumping any prior `runnext` G to the Local Run Queue).
2. Switching: When running G yields, finishes, or blocks, M immediately pops the next G from `runnext` or LRQ in user space, no OS kernel calls.

Phase 2: Slow Path (Parking, Global Queue, & Syscall Handoff)
1. Parking (`gopark`): When G waits on a channel or mutex, Go puts G into a Wait Queue (asleep) and detaches it from M. M never blocks. It runs the next G from P.
2. Global Queue & Work Stealing: Excess Gs (>256) spill into the GRQ (Global Run Queue). If P's LRQ becomes empty, P checks the GRQ or steals half of another P's LRQ.
3. Blocking OS Syscall: If G makes a blocking OS call (like disk I/O), M freezes. Go detaches P from M and hands P to another OS thread (M2) so queued Gs keep running.
---------------------------
<Step-by-Step Walkthrough (Multiple Goroutines Competing for 1 P & M)>

Assume GOMAXPROCS = 1 (one active P1 and M1) and G1 is currently running:

1. G1 spawns G2, G3, and G4:
   - G2 goes into P1's `runnext` slot.
   - When G3 spawns, G2 is bumped to P1's Local Run Queue (LRQ) and G3 takes `runnext`.
   - When G4 spawns, G3 is bumped to LRQ `[G2, G3]` and G4 takes `runnext`.
2. G1 blocks (e.g., waiting on a channel receive or mutex):
   - Go calls `gopark(G1)`. G1 leaves M1 and enters the channel/mutex Wait Queue (consuming zero CPU).
   - M1 immediately pulls G4 from `runnext` and starts executing it.
3. G4 finishes execution:
   - G4 exits (`goexit`), its `g` struct is recycled into the `gFree` pool, and M1 pulls G2 from the front of P1's LRQ.
4. G2 unblocks G1 (e.g., sends data to G1's channel or unlocks the mutex):
   - G2 calls `goready(G1)`. Go removes G1 from the Wait Queue, marks it `_Grunnable`, and places it into P1 `runnext` slot.
   - Note: G1 does NOT preempt G2 immediately; G1 waits in `runnext` until G2 yields, blocks, finishes, or gets preempted (~10 ms time slice).
5. G2 finishes -> G1 resumes:
   - Once G2 finishes, M1 grabs G1 from `runnext` and resumes where G1 left off.

<Step-by-Step Diagram: G1, G2, G3, and G4 Sharing 1 P & M (GOMAXPROCS = 1)>

[ STEP 1: G1 Spawns G2, G3, and G4 ]
  Running on M1:    [ G1 ]
  P1 runnext:       [ G4 ]            <── Latest spawned G takes fast-path slot
  P1 Local Queue:   [ G2 ] -> [ G3 ]  <── Older Gs bumped to LRQ
  Wait Queue:       (empty)


[ STEP 2: G1 Blocks on Channel or Mutex (gopark) ]
  Running on M1:    [ G4 ]            <── M1 immediately pulls G4 from runnext!
  P1 runnext:       (empty)
  P1 Local Queue:   [ G2 ] -> [ G3 ]
  Wait Queue:       [ G1 (asleep via gopark) ]  <── G1 yields M1, uses 0 CPU


[ STEP 3: G4 Finishes -> M1 Pulls G2 from Local Queue ]
  Running on M1:    [ G2 ]            <── G4 exits; M1 takes front of LRQ
  P1 runnext:       (empty)
  P1 Local Queue:   [ G3 ]
  Wait Queue:       [ G1 (asleep) ]


[ STEP 4: G2 Unblocks G1 (goready) ]
  Running on M1:    [ G2 ]            <── G2 keeps running (no immediate preemption)
  P1 runnext:       [ G1 (woken up!) ]<── goready moves G1 to runnext
  P1 Local Queue:   [ G3 ]
  Wait Queue:       (empty)


[ STEP 5: G2 Finishes -> G1 Resumes on M1 ]
  Running on M1:    [ G1 ]            <── M1 grabs G1 from runnext & resumes
  P1 runnext:       (empty)
  P1 Local Queue:   [ G3 ]
  Wait Queue:       (empty)
