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
* **Syscall Recovery**: Total threads can exceed `GOMAXPROCS` while some sit blocked in kernel calls. Once a blocked thread finishes, it tries to grab an idle `P` (fast path). If no `P` is free, `M` parks its goroutine on GRQ and puts `M` to sleep in idle thread pool.

## Goroutine Memory: Stack vs. Heap

Each goroutine owns an isolated, dynamically resized stack starting at **2 KB**, while all goroutines share one garbage-collected process heap.

[Stack vs Heap: What Actually Happens in Physical Memory and CPU Registers](https://dev.to/syed_anzar/stack-vs-heap-what-actually-happens-in-physical-memory-and-cpu-registers-30j8)

### Memory Layout Diagram (Mermaid)

```mermaid
flowchart TB
    subgraph Stacks["Private Goroutine Stacks (Top / High Addresses)"]
        direction LR
        subgraph G1["G1 Stack (2 KB)"]
            F1["main(): x = 10, ptrA"]
            F2["helper(): y = 20"]
            F1 --> F2
        end
        subgraph G2["G2 Stack (4 KB)"]
            F3["worker(): ptrB"]
        end
    end

    subgraph Heap["Shared Process Heap (GC Managed)"]
        direction LR
        ObjA["&User{...} (Obj A)"]
        ObjB["[]int{...} (Obj B)"]
        Chan["Shared Channel"]
        GStruct["runtime.g (~400 B) & Stack Backing"]
    end

    F1 -->|One-way pointer| ObjA
    F3 -->|One-way pointer| ObjB
```

### Stack vs. Heap Comparison

* **Private Stacks at Top**: Owned strictly by one goroutine. Starts at **2 KB** and doubles when full (up to 1 GB on 64-bit). Function returns clean up frames instantly via stack pointer movement with zero GC overhead.
* **One-Way Pointers Only**: Stack variables can point to heap objects, but heap objects or other goroutines never hold pointers into a stack because growing a stack copies it to a new memory address.
* **Shared Heap**: Accessible across all goroutines. Managed by Go's allocator (`mcache` -> `mcentral` -> `mheap`) and cleaned up by a concurrent mark-and-sweep garbage collector.
* **Runtime Metadata**: Every goroutine's `runtime.g` descriptor (~400 bytes) and initial stack buffer live in heap/runtime memory.

### How Go Decides: Escape Analysis

Go's compiler automatically puts variables on the stack or heap at compile time:

* **Stays on Stack**:
    * Local variables whose lifetime ends with the function: Primitive values (int, bool), fixed-size arrays, and structs that never leave the function.
    * Function call state: Return addresses, parameters, and local pointers.
* **Escapes to Heap**:
  * Returns a pointer to a local variable (`return &x`).
  * Variables captured by closures that outlive the enclosing function (`go func()`).
  * Pointers sent over channels or stored in global variable/slice/map that outlives the scope.
  * Values boxed into `interface{}` / `any` when concrete types cannot be proven statically.
  * Too large for the stack or size unknown at runtime (`make([]int, n)`).

Can inspect these decisions directly by running: `go build -gcflags="-m" main.go`

## How Multiple Goroutines Share M (OS Threads) & P (Logical Processors)

Whether synchronizing with channels or `sync.Mutex`, the Go runtime uses same user-space scheduler lifecycle (`runqueues, gopark, and goready`) to multiplex goroutines onto OS threads.

### Restaurant Kitchen Analogy

* **Hardware Cores**: Stove burners providing raw compute power.
* **OS Threads (**`M`**)**: Cooks actively working at the stoves.
* **Logical Processors (**`P`**)**: Ticket rails holding queued orders alongside local prep stations.
* **Goroutines (**`G`**)**: Individual meal tickets waiting to be prepared.

> A cook (M) needs a ticket rail (P) to cook orders (G). If one dish hits a slow external delay, the cook hands the ticket rail to another cook so remaining orders finish without stalling.

### Fast Path vs. Slow Path (Goroutine Scheduling)

* **Fast Path (~100–200 ns, lock-free)**:
  * Spawning places a new task into `P`'s priority slot (`runnext`), pushing any prior occupant into the local ring buffer.
  * When an active task yields or completes, the thread grabs the next ready item in user space without calling the OS kernel.
* **Slow Path (Parking, Overflow, & Kernel Delays)**:
  * **Parking**: Waiting on a channel or lock moves a task to a sleep queue and detaches it from the thread, keeping CPU usage at zero.
  * **Overflow & Balancing**: Excess tasks (> 256) spill into the shared global queue; idle processors pull from there or steal half of a busy peer's backlog.
  * **Blocking Calls**: Disk I/O freezes the underlying thread, prompting Go to detach `P` and pair it with a fresh thread.

### Step-by-Step Lifecycle (`GOMAXPROCS = 1`)

```mermaid
flowchart LR
    S1["1. Spawn: Active task creates 3 peers; latest takes priority slot, older two queue"] --> S2["2. Park: Active task waits on channel; thread immediately runs priority task"]
    S2 --> S3["3. Exit: Priority task finishes; thread pulls oldest item from local queue"]
    S3 --> S4["4. Wake: Running task signals channel; sleeping task moves to priority slot without preempting"]
    S4 --> S5["5. Resume: Running task finishes; thread picks up woken task from priority slot"]
```

1. **Spawning**: While the initial task executes, three newly created peers arrive—the newest claims `runnext`, shifting the earlier two into the local queue.
2. **Blocking**: The active task pauses on a channel receive; Go moves it to a wait list (`gopark`) and immediately runs the item waiting in `runnext`.
3. **Completion**: Once that priority task exits (`goexit`), its descriptor returns to a free pool and the thread pulls the next item from the front of the local queue.
4. **Unblocking**: That running task sends a signal (`goready`), waking the original task and placing it in `runnext` without interrupting the current work (~10 ms time slice).
5. **Resuming**: As soon as the active task finishes, the thread grabs the woken task from `runnext` and continues its execution.
