# Go Goroutine Notes

## Core Concepts

* **Concurrency vs. Parallelism**: Concurrency splits a program into independent tasks and defines how they safely share data. Parallelism runs multiple tasks at the exact same instant across separate CPU cores.
* **Go's CSP Model**: Instead of threads fighting over shared memory with locks, Go uses **Communicating Sequential Processes (CSP)**—independent units pass messages through channels.
* **Amdahl's Law**: Concurrency does not guarantee faster code. Serial steps cap maximum speedup: if 50% of work runs concurrently, even infinite cores top out at a **2x** speedup; if 75% is parallel, the ceiling is **4x**.
* **Concurrency Limits**: Max # of goroutines that may run in parallel = `GOMAXPROCS` (# of available CPU cores = 10 for my Mac), while total active goroutines could reach hundreds of thousands or millions, depending on RAM.

## The GMP Scheduler Model

Go multiplexes **M** lightweight goroutines onto **N** OS threads in user space using 3 structures:

* **G (Goroutine)**: A lightweight task backed by a `runtime.g` struct and a dynamic stack starting at **2 KB** (vs. 1-8 MB for an OS thread).
* **M (Machine)**: An OS thread scheduled by the kernel to execute instructions on physical CPU core.
* **P (Processor)**: A logical context holding a lock-free Local Run Queue (LRQ); the count equals `GOMAXPROCS` (# of CPU cores).

## Processes vs. Threads vs. Goroutines

| Attribute | Process | OS Thread | Goroutine |
| --- | --- | --- | --- |
| Definition | Independent program in execution (resource container) | Smallest unit of execution scheduled by the OS kernel | Lightweight user-space task scheduled by Go runtime |
| Memory | Isolated virtual address space (Code, Data, Heap, Stack) | Shares process Code, Data, + Heap; private Stack | Shares process Code, Data, Heap, + underlying OS threads; private Stack |
| Initial Stack Size | ~1–8 MB (full virtual address space) | 512 KB (macOS) – 8 MB (Linux) fixed upfront | 2 KB dynamic (grows/shrinks up to 1 GB) |
| Scheduled By | OS Kernel (Preemptive) | OS Kernel (Preemptive) | Go Runtime GMP Scheduler (M:N user-space) |
| Context Switch Cost | Expensive (~1–5 µs; kernel trap + flushes TLB/memory map) | Moderate (~1–2 µs; kernel trap + full register save) | Ultra-Fast (~100–200 ns; user-space, saves only few registers, no kernel trap) |
| Communication | IPC (sockets, pipes, shared memory) | Shared memory + locks (mutex, semaphores) | Channels (CSP message passing) or sync.Mutex |
| Fault Isolation | High: 1 process crash does not crash other processes | Low: Unhandled crash in 1 thread kills the whole process. Since shared memory may be corrupted, OS kills whole parent process, with all threads in it! | Low: Unrecovered crash (panic) in 1 goroutine kills whole process! Go runtime exits whole OS process. All healthy goroutines in all OS threads in that 1 process die. |
| Creation/Termination | Heavy/Slow (us to ms). Heavy OS setup | Medium (10s of us). Kernel call + stack allocation | Very Low (hundreds of ns; user-space struct) |
| Scalability | Hundreds to low thousands per PC | Thousands per process (limited by RAM/OS limits) | Hundreds of thousands to millions per process |

* **Process**: An isolated resource container with separate virtual memory (~1–8 MB initial stack), heavy kernel switching (~1–5 µs), IPC communication, and full crash isolation.
* **OS Thread**: A kernel-scheduled unit sharing process heap/globals with a fixed stack (512 KB–8 MB), ~1–2 µs context switches, and shared-memory locking; an unhandled crash terminates the entire process.
* **Goroutine**: A runtime-scheduled task starting at a 2 KB dynamic stack (up to 1 GB) with ~100–200 ns user-space switches and channel messaging; an unrecovered panic also terminates the process.

> **Interview Summary**: A process is an isolated resource container with its own memory space. An OS thread runs inside a process, shares its heap and globals, and is scheduled by the OS kernel with a fixed ~1–8 MB stack. A goroutine is a lightweight user-space task starting at just 2 KB, multiplexed M:N onto OS threads by Go's runtime scheduler for fast ~100 ns context switches and CSP channel communication.

## How the GMP Scheduler Works

### Visual Architecture (Mermaid)

```mermaid
flowchart TB
    subgraph UserSpace["Go Process (User Space)"]
        M1["M1 (OS Thread)"] -->|binds to| P1
        M2["M2 (OS Thread)"] -->|binds to| P2
        M3["M3 (OS Thread)"] -.->|takes over when M1 blocks in a syscall| P1
        subgraph P1["P1 (Logical Processor)"]
            R1["Running: G1"]
            LRQ1["LRQ: G2 -> G3"]
        end
        subgraph P2["P2 (Logical Processor)"]
            R2["Running: G4"]
            LRQ2["LRQ: G5 -> G6"]
        end
        GRQ["Global Run Queue (GRQ): G7 -> G8"]
        P1 <-->|Work Stealing| P2
        GRQ -.->|supplies runnable goroutines| P1
    end
    subgraph Kernel["OS Kernel"]
        C1["CPU Core 1"]
        C2["CPU Core 2"]
    end
    M1 --> C1
    M2 --> C2
```

### Core Scheduling Mechanics

1. **Binding**: To run Go code, an OS thread (`M`) must pair with a logical processor (`P`). The M then pulls a G (goroutine) from that P's Local Run Queue (LRQ) and runs it.
2. **User-Space Swapping**: When a G waits (on a channel, lock, or network I/O), the runtime parks it and swaps in another G on the same `M` in ~100–200 ns without asking OS kernel.
3. **Syscall Handoff**: If a G makes a blocking OS call (such as disk I/O), `M1` can block in the kernel. The runtime can detach `P1` from `M1` and hand it to another OS thread (`M3` in the diagram). The local run queue stays with `P1`, so `M3` can run the goroutines already queued there.
4. **Work Stealing**: When a `P` empties both its Local Run Queue and the shared Global Run Queue (GRQ), it steals half the backlog from a different `P` to keep CPU cores busy.

### Scheduler Queues

1. `runnext` **(Inside each** `P`**)**: Single-slot fast cache for the next goroutine to run, maximizing CPU cache locality.
2. **Local Run Queue (LRQ, Inside each** `P`**)**: Each P (not M) owns a lock-free circular queue storing up to 256 ready goroutines per processor.
3. **Global Run Queue (GRQ, Shared runtime)**: Overflow queue for excess (> 256) goroutines and goroutines waking from syscalls when all processors are busy.
4. **Wait Queues (**`sudog`**)**: Attached to channels/mutexes. Hold sleeping/parked goroutines till `goready` wakes them.

### Key Cardinality Rules

* **Goroutines to Threads (Many-to-1 over time)**: Many goroutines take turns on 1 `M` through rapid user-space switches.
* **Threads to Processors (Strictly 1-to-1 while active)**: Each `P` may have at most 1 `M` at all times, eliminating lock contention on local queues and memory caches.
* **Syscall Recovery**: Total threads can exceed `GOMAXPROCS` while some are blocked in kernel calls. Once a blocked thread finishes, `M` tries to grab its previous `P` or an idle one (fast path). If no `P` is free, the runtime adds the goroutine to GRQ as "runnable," then `M` can go idle (slow path).

## Goroutine Memory: Stack vs. Heap

Each goroutine gets its own isolated, dynamically-sized stack starting at **2 KB**, while all goroutines share 1 garbage-collected process heap.

[Stack vs Heap: What Actually Happens in Physical Memory and CPU Registers](https://dev.to/syed_anzar/stack-vs-heap-what-actually-happens-in-physical-memory-and-cpu-registers-30j8)

### Memory Layout Diagram (Mermaid)

Conceptual memory layout

```mermaid
flowchart TB
    subgraph Stacks["High Memory Addresses (Grows downward in each goroutine's stack)"]
        subgraph G1["Goroutine G1 · Private Stack (2 KB)"]
            Main["Frame: main()<br/>local var x = 10<br/>pointer → [Obj B]"]
            Helper["Frame: helper()<br/>local var y = 20"]
            Main --> Helper
        end
        subgraph G2["Goroutine G2 · Private Stack (4 KB)"]
            Worker["Frame: worker()<br/>pointer → [Obj A]"]
        end
    end

    Gap["Unallocated Virtual Space"]

    subgraph Shared["SHARED PROCESS HEAP (Managed by Go Allocator & GC)"]
        ObjB["[Obj B]<br/>&User{...}"]
        ObjA["[Obj A]<br/>[]int{...}"]
        Channel["Shared Channel"]
    end

    Stacks ~~~ Gap
    Gap ~~~ Shared
    Main --> ObjB
    Worker --> ObjA
```

- **Private Stacks at Top**: Each goroutine (G1, G2) gets its own isolated stack starting at **2 KB**. Function calls push new frames on stack to lower memory addresses, and returning functions pops frames off stack instantly, without garbage collector.
- **Shared Heap**: All goroutines read/write to same heap in their 1 process. Any data that outlives a function call (like `&User{...}`) or is shared across goroutines (like channels or shared structs) lives here.
- **One-Way Pointers (Stack → Heap)**: Pointers on goroutine's stack can safely point down to objects on heap (`pointer -> [Obj A]`). But pointers never point from heap to stack or from 1 goroutine's stack to another stack, since a stack can be copied to a brand-new address when it grows.

The Go runtime and compiler manage memory across stack/heap to keep concurrency lightweight/fast:

### Goroutine Stacks (Private & Fast)

- **Starts tiny and grows on demand.** Unlike OS threads that reserve a fixed 1–2 MB stack, a goroutine starts with just 2 KB. If it runs out of space, the runtime allocates a new, larger contiguous stack (usually double the size) and copies the existing frames over.
- **Stores local, short-lived data.** Function parameters, return addresses, and local variables that do not outlive their function call live here.
- **Less Garbage Collector use.** Memory reclaimed automatically by moving the stack pointer when a function returns, so garbage collector never must clean up stack variables.
- **No sharing between goroutines.** Since a goroutine's stack can be reallocated and moved to new memory address when it grows, a goroutine can never point to another goroutine's stack.

### Shared Heap (Global & Garbage-Collected)

- **Shared across entire 1 process.** Any data that must be shared between goroutines, or live longer than the function that created it, is put on heap.
- **Managed by Garbage Collector.** Since heap lifetimes aren't tied to function calls, Go runs a concurrent mark-and-sweep garbage collector to find unreachable objects and free them.
- **More expensive to allocate.** Allocating on heap requires finding free spans via Go's allocator `mcache -> mcentral -> mheap`) and adds work for garbage collector later.
- Goroutines usually share heap memory in 1 shared process. But **goroutines in different processes can access the same memory only if OS explicitly maps it into both processes**, like shared memory mapping.

| GOROUTINE 1 PRIVATE STACK (2 KB+)                                     | SHARED PROCESS HEAP (GC)                 |
| --------------------------------------------------------------------- | ---------------------------------------- |
| - Function call stack frames                                          | - `runtime.g` struct (~400B)             |
| - Local variables that do not escape                                  | - Shared structs, maps, slices, channels |
| - Function arguments & return values                                  |                                          |
| - Stack backing (at first 2 KB, managed by runtime’s stack allocator) |                                          |
| - Pointers pointing to --->-------------                              | ---> Escaped local variables             |

| Feature            | Goroutine Stack                                     | Shared Heap                                                                                                                     |
| ------------------ | --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Ownership          | Private to each 1 goroutine                         | Shared by all goroutines in the process                                                                                         |
| Initial / Max Size | Starts at 2 KB. Grows up to 1 GB (64-bit CPU)       | Grows dynamically up to available system RAM                                                                                    |
| Cleanup            | Instant (function return pops the stack frame)      | Concurrent Garbage Collector (GC)                                                                                               |
| Allocation Speed   | Extremely fast (just move stack pointer)            | Slower (allocator lookup + GC tracking)                                                                                         |
| Lifespan           | Tied strictly to function call frame (LIFO)         | Lives till it becomes unreachable and GC sweeps it.                                                                             |
| Synchronization    | None (only 1 goroutine ever touches its own stack). | Needs synchronization (locks, atomics, or channels) when concurrent access to same data has a write. Concurrent reads are safe. |

### How Go Decides: Escape Analysis

Go's compiler automatically puts variables on stack or heap at compile time:

* **Stays on Stack**:
  * Local variables whose lifetime ends with the function: Primitive values (`int, bool`), fixed-size arrays, and structs that never leave the function.
  * Function call state: Return addresses, parameters, and local pointers.
* **Escapes to Shared Heap**:
  * Returns a pointer to a local variable (`return &x`).
  * Variables captured by closures that outlive the enclosing function (`go func()`).
  * Pointers sent over channels or stored in global variable/slice/map that outlives the scope.
  * Values boxed into `interface{}` / `any` when concrete types cannot be proven statically.
  * Too large for the stack or size unknown at runtime (`make([]int, n)`).

Inspect these decisions directly by running: `go build -gcflags="-m" main.go`

## How Multiple Goroutines Share M (OS Threads) & P (Logical Processors)

Whether synchronizing with channels or `sync.Mutex`, Go runtime uses same user-space scheduler lifecycle (`runqueues, gopark, and goready`) to multiplex goroutines onto OS threads.

### Restaurant Kitchen Analogy

* **Physical CPU Cores**: Stove burners giving raw compute power.
* **OS Threads (**`M`**)**: Cooks actively working at stoves.
* **Logical Processors (**`P`**)**: Ticket rails holding queued orders (Local Run Queue) near local prep stations (mcache).
* **Goroutines (**`G`**)**: Order meal tickets waiting to be made.

> A cook (M) needs a ticket rail (P) to cook orders (G). If one dish hits a slow external delay, the cook hands the ticket rail to another cook so remaining orders finish without delay.

### Fast Path vs. Slow Path (Goroutine Scheduling)

* **Fast Path (~100–200 ns, lock-free)**:
  * Spawning (`go fn()`) places new goroutine into `P`'s priority slot (`runnext`), pushing any prior `runnext` goroutine into Local Run Queue.
  * When running goroutine blocks or completes, the thread grabs the next ready item (from `runnext` or LRQ) in user space without calling OS kernel.
* **Slow Path (Parking, Overflow, & Kernel Delays)**:
  * **Parking**: Waiting on a channel or lock moves a goroutine to a sleep queue and detaches it from the thread, keeping CPU usage at zero.
  * **Overflow & Work Stealing**: Excess goroutines (> 256) spill into shared Global Run Queue. If processor's LRQ gets empty, idle processors check GRQ or steals half of another processor's LRQ.
  * **Blocking Calls**: Disk I/O freezes the underlying thread, prompting Go to detach `P` and pair it with a fresh thread.

### Step-by-Step Lifecycle (`GOMAXPROCS = 1`)

In this example, M1 holds only P1 throughout. G1 starts out running. Each row shows state **after** the event.

| Event                                                                                                                         | Running on M1 | P1 `runnext` | P1 Local Run Queue (front first) | Channel wait queue |
| ----------------------------------------------------------------------------------------------------------------------------- | ------------- | ------------ | -------------------------------- | ------------------ |
| 1. **Spawn.** G1 starts G2, G3, and G4. Each new goroutine takes `runnext`, moving its previous goroutine to the local queue. | **G1**        | G4           | G2 → G3                          | —                  |
| 2. **Park.** G1 blocks on a channel receive (`gopark`). M1 takes G4 from `runnext`.                                           | **G4**        | —            | G2 → G3                          | G1                 |
| 3. **Exit.** G4 finishes. M1 takes G2 from front of local queue.                                                              | **G2**        | —            | G3                               | G1                 |
| 4. **Wake.** G2 sends on the channel. The runtime makes G1 runnable (`goready`) and puts it in `runnext`. G2 keeps running.   | **G2**        | G1           | G3                               | —                  |
| 5. **Resume.** G2 finishes. M1 takes G1 from `runnext`, and G1 resumes at the channel receive.                                | **G1**        | —            | G3                               | —                  |
| 6. **Run G3.** G1 finishes. M1 takes G3 from the front of the local queue.                                                    | **G3**        | —            | —                                | —                  |
| 7. **Finish.** G3 finishes. All four goroutines have exited.                                                                | —             | —            | —                                | —                  |

**Execution on M1:** G1 → G4 → G2 → G1 resumes → G3 → all 4 finished
