# Go Channel Notes

## 1. Core Basics & Memory

* **Creation:** Channels must be allocated before use (`ch := make(chan int)`), just like maps and slices.
* **Reference Type:** The Go runtime represents a channel value as a pointer to an `hchan` struct. Passing the channel to a function copies the channel pointer, so caller/callee share the same underlying channel. Sending `ch <- v` transfers a copy of v based on channel’s element type. If that value has pointers, the data they point to remains shared.
* **Zero Value:** The zero value of an uninitialized channel is `nil`.
* **Synchronization (open channels):**
  - UNBUFFERED: A send and a receive must rendezvous. Whichever arrives first waits for the other.
  - BUFFERED: A send can proceed if a receiver is waiting or buffer has room (not full). A receive can proceed if the buffer contains a value. Otherwise, the operation blocks.

---

## 2. Send & Receive Syntax

```go
ch <- v   // SEND: Put v into ch (blocks until a receiver or buffer slot is ready)
v := <-ch // RECEIVE: Pull a value from ch into v (blocks until a value is ready)
```

### Mental Model: The Mailbox

* **Send (**`ch <- v`**):** You hold a package (`v`) and wait for the mailbox (`ch`) to have room or someone to take it.
* **Receive (**`v := <-ch`**):** You hold an empty hand (`v`) and wait for a package to appear in the mailbox (`ch`).

---

## 3. Channel Directions & Shorthand Patterns

### Directional Function Parameters

Restricting channel direction in function signatures prevents accidental misuse at compile time:

* `ch chan<- int` — **Send-only** inside the function.
* `ch <-chan int` — **Receive-only** inside the function.

### Fan-In Shorthand (`ch2 <- <-ch1`)

From Rob Pike's fan-in pattern (merging multiple input channels into 1 output channel: https://go.dev/talks/2012/concurrency.slide#27), `ch2 <- <-ch1` expands to two blocking steps:

1. `val := <-ch1` — Blocks until `ch1` yields a value.
2. `ch2 <- val` — Blocks until `ch2` accepts `val`.

> **Interview Gotcha:** `ch2 <- <-ch1` skips the comma-ok check (`val, ok := <-ch1`). Once `ch1` is closed and drained, every receive returns a zero value immediately. The loop keeps forwarding zeros as long as `ch2` accepts them.

---

## 4. Unbuffered vs. Buffered Channels

* **Unbuffered (**`make(chan int)`**):** Has no storage capacity; every send must rendezvous with a receive. The first arrival waits if its counterpart has yet to arrive.
* **Buffered (**`make(chan int, N)`**):** Holds up to `N` items in a queue. "Sends" a block when buffer is full. "Receives" a block when buffer is empty.

---

## 5. Channel Behavior Reference (Table 12-1, *Learning Go (2nd Ed)*)

| Operation                 | Unbuffered, Open          | Unbuffered, Closed                                                                            | Buffered, Open                             | Buffered, Closed                                                                    | `nil` Channel      |
| :------------------------ | :------------------------ | :-------------------------------------------------------------------------------------------- | :----------------------------------------- | :---------------------------------------------------------------------------------- | :----------------- |
| **Receive** (`v := <-ch`) | Blocks till item sent     | Returns zero value and `ok == false` | Blocks if empty                            | Returns queued values with `ok == true`, then zero values with `ok == false` | **Blocks forever** |
| **Send** (`ch <- v`)      | Blocks till item received | **PANIC**                                                                                     | Blocks if full                             | **PANIC**                                                                           | **Blocks forever** |
| **Close** (`close(ch)`)   | Succeeds                  | **PANIC**                                                                                     | Succeeds (buffered values remain readable) | **PANIC**                                                                           | **PANIC**          |

### Interview Terminology Tip

* Always say **"blocks"** (for an open channel waiting on another goroutine) and **"blocks forever"** (for a `nil` channel) rather than casual words like "pauses" or "hangs".
* Use `v, ok := <-ch` to tell if a zero value came from an actual send (`ok == true`) or a closed, drained channel (`ok == false`).

---

## 6. The Channel Header and Its Queues

These notes adapt the tables, diagrams, and selected examples from Kanishk's two-part Medium series. The implementation details were checked against Go 1.27.3. The language spec defines the observable behavior. [Go specification](https://go.dev/ref/spec#Channel_types) · [Runtime channel source](https://go.dev/src/runtime/chan.go)

### The `hchan` struct

The article's abbreviated layout shows the fields involved in ordinary sends and receives.

```go
type hchan struct {
       qcount   uint
       dataqsiz uint
       buf      unsafe.Pointer
       elemsize uint16
       closed   uint32
       sendx    uint
       recvx    uint
       recvq    waitq
       sendq    waitq
       lock     mutex
}
```

| Field                  | Role                                                                                                                                                        |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `qcount`               | Number of values now stored in the buffer.                                                                                                                  |
| `dataqsiz`             | Buffer capacity in elements. 0 means an unbuffered channel.                                                                                                 |
| `buf`                  | Points to the backing storage when the buffer needs storage. Zero-sized element types can have logical buffer slots without allocating bytes for each slot. |
| `elemsize`, `elemtype` | Element size in bytes and runtime type information. The runtime uses them to locate slots and perform typed copies and clears.                              |
| `closed`               | Marks that the channel has been closed. Any buffered values remain available to receive.                                                                    |
| `sendx`                | Index of the next buffer write when space is available.                                                                                                     |
| `recvx`                | Index of the next buffer read when a value is available.                                                                                                    |
| `recvq`                | Queue of operations waiting to receive a value.                                                                                                             |
| `sendq`                | Queue of operations waiting to send a value.                                                                                                                |
| `lock`                 | Internal runtime mutex protecting the channel and certain fields on its waiting records.                                                                    |
| `timer`, `bubble`      | Additional fields in the checked runtime for timer-backed channels and `testing/synctest` bookkeeping.                                                      |

### Circular ring buffer

A ring buffer uses a fixed array and wraps each index to zero after the last slot. A send writes at `sendx` and increments `qcount`. An ordinary buffered receive reads and clears the slot at `recvx` and decrements `qcount`. Each operation advances its own index. No array elements shift.

```text
                    wrap from slot 1 to slot 0
                  +-----------------------------+
                  v                             |
             +--------+         +--------+      |
             | slot 0 | ------> | slot 1 | -----+
             +--------+         +--------+
```

Part 1's capacity-two example starts with `ch := make(chan int, 2)`.

| Operation | Slot 0 | Slot 1 | `sendx` | `recvx` | `qcount` | FIFO order |
| --- | --- | --- | ---: | ---: | ---: | --- |
| Start | · | · | 0 | 0 | 0 | empty |
| Send 10 | 10 | · | 1 | 0 | 1 | 10 |
| Send 20 | 10 | 20 | 0 | 0 | 2 | 10, 20 |
| Receive 10 | · | 20 | 0 | 1 | 1 | 20 |
| Send 30 | 30 | 20 | 1 | 1 | 2 | 20, 30 |
| Receive 20 | 30 | · | 1 | 0 | 1 | 30 |
| Receive 30 | · | · | 1 | 1 | 0 | empty |

The two indices coincide when the ring is full or empty. `qcount` distinguishes those states. For an unbuffered channel, there is no ring of values and the parties rendezvous directly.

### `sendq`, `recvq`, and `sudog`

```text
hchan
  |
  +-- buf    -> array slots holding accepted values
  |
  +-- sendq  -> [sudog: G1, source] <-> [sudog: G2, source]
  |
  +-- recvq  -> [sudog: G3, destination]
```

The two queue rows illustrate their record layouts independently. Typically at least one queue is empty. A `waitq` has head and tail pointers to a doubly linked list of `sudog` records. Each record associates a goroutine with a waiting operation and can point to the send value or receive destination. One blocked `select` can register several records. In the special case of an unbuffered channel with both send and receive cases in the same `select`, both queues can contain records for that goroutine.

For a buffered channel, queued values imply an empty `recvq`, and free buffer slots imply an empty `sendq`. The runtime normally takes eligible waiters from the front of a queue. Which goroutine arrives first or runs first after a wakeup depends on scheduling.

## 7. Send, Receive, Close, and Select

### Send flow (Part 1's visual flow and Part 2's coordination diagram)

The articles depict the same send path twice. This version shows the order of the checks and where each branch releases the lock. It covers the main path for a non-nil channel.

```text
                  Sender executes ch <- v
                            |
                       Lock hchan
                            |
                      Channel closed?
                 yes /             \ no
        Unlock and panic       Receiver in recvq?
                              yes /           \ no
                  Copy to receiver          Buffer space?
                  Unlock, ready G          yes /       \ no
                                   Write at sendx      Enqueue in sendq
                                   Advance sendx       Park G and release
                                   Increment qcount    lock in park commit
                                   Unlock              |
                                                       v
                                              Resume after receive
                                              or panic after close
```

Part 2 also presents the path as a control-flow tree. This version includes the nonblocking case.

```text
send(c, value)
|-- nil channel: park forever, or report unavailable for a nonblocking send
|-- nonblocking fast path: report unavailable if observed open and full
`-- lock(c)
    |-- closed: unlock, panic
    |-- eligible receiver: dequeue, copy value, unlock, ready receiver
    |-- free slot: write value, advance sendx, increment qcount, unlock
    |-- nonblocking: unlock and report unavailable
    `-- blocking: enqueue sender and park with an unlock callback
```

### Receive flow

```text
receive from non-nil c, under hchan.lock
|-- closed and empty: return zero value, ok=false
|-- open with eligible sender
|   |-- unbuffered: copy directly from sender
|   `-- buffered: take oldest value and fill its slot from sender
|       then advance ring indices, keeping qcount unchanged
|   unlock and ready sender
|-- buffered value available: read and clear slot, advance recvx,
|   decrement qcount, unlock
|-- nonblocking: unlock and report unavailable
`-- blocking: enqueue in recvq and park with an unlock callback
```

The full-buffer case is easy to miss. If the buffer holds `[10, 20]` and a send of `30` is waiting, the receive returns `10`. The sender's `30` fills the vacated slot and the next receive still returns `20`.

```text
Before:  receiver <- [10, 20]       sendq: [sender of 30]
After:   receiver gets 10           buffer order: [20, 30]
                                    sender of 30 becomes runnable
```

### Internal summary table (Part 1)

| Channel action | Runtime behavior |
| --- | --- |
| `ch <- val` | Check for closure, then hand off to a waiter in `recvq`, write to the buffer, or enqueue in `sendq` and park. |
| `<-ch` | Return zero/false if closed and drained. Otherwise pair with a waiting sender, read a buffered value, or enqueue in `recvq` and park. The full-buffer handoff preserves FIFO order. |
| `close(ch)` | Set the closed flag, dequeue blocked receivers and senders, unlock, and make those goroutines runnable. Receivers return zero/false. Blocked senders panic when resumed. Buffered values remain readable. |
| `select` | Evaluate channel operands and send values, then choose among ready communications. If none can proceed, run `default` if present or wait. |

### Select and fairness

Go evaluates channel operands and send right-hand sides once in source order on entry to a `select`. If multiple communications can proceed, the spec calls for a uniform pseudo-random choice among them. In the general runtime path, Go uses a randomized polling order and acquires channel locks in a consistent order. If it must wait, it registers wait records on the participating channels, parks, and removes the losing registrations after waking. A case on a nil channel can never proceed. Random selection gives ready cases a chance on each call and provides no guarantee against starvation over time. [Select specification](https://go.dev/ref/spec#Select_statements) · [Runtime select source](https://go.dev/src/runtime/select.go)

Part 1's send-or-receive example, adapted as a helper:

```go
func exchange(ch1 chan<- int, ch2 <-chan int) {
       select {
       case ch1 <- 1:
               fmt.Println("Sent to ch1")
       case v, ok := <-ch2:
               fmt.Println("Received from ch2:", v, ok)
       default:
               fmt.Println("Nothing ready")
       }
}
```

## 8. Parking, Runtime Mutexes, and Futexes

A **G** is a goroutine, an **M** is an OS thread, and a **P** supplies the resources an M needs to execute Go code. Two different waits can happen on the same channel operation.

| What is unavailable? | Who waits? | How progress resumes |
| --- | --- | --- |
| A channel value, buffer slot, or matching operation | The current **G** registers in `sendq` or `recvq`. `gopark` moves it out of execution, and the park callback releases the channel lock. The M can run other goroutines. | A counterpart or `close` completes the waiting operation and calls `goready` after unlocking. The scheduler can then run the G. |
| The internal channel mutex | A contending **M** may briefly spin on atomic lock state. Under sustained contention it may sleep using an OS-specific wait primitive. | Unlock makes the lock available and may wake a waiting thread so it can compete for the lock. |

```text
Channel operation must wait
  G running -> enqueue sudog -> gopark and release channel lock
             -> G waiting -> counterpart or close calls goready
             -> G runnable -> scheduler resumes G

Channel lock is contended
  M tries atomic acquisition -> may spin -> may sleep at OS level
                             <- retry after wakeup
```

### What the internal mutex does

`hchan.lock` is a runtime mutex distinct from application-level `sync.Mutex`. The `key uintptr` in Part 2's abbreviated mutex sketch represents internal lock state. Its encoding and wait implementation depend on Go version and platform. Atomic operations such as compare-and-swap (CAS) let a thread acquire or update the lock state without a kernel call on the fast path. Short spinning can save a sleep and wake when the holder releases soon. It can also burn CPU and increase cache traffic under contention. Some nonblocking send and receive failures return via fast checks before taking the channel lock. [Runtime mutex source](https://go.dev/src/runtime/lock_spinbit.go)

### What a futex does

A **futex**, short for **fast userspace mutex**, is a Linux primitive for waiting on a shared memory word. Code can update the word atomically in userspace. When a thread needs to wait, the kernel checks whether the word still contains the expected value and sleeps the thread if it does. A wake operation can notify a waiter after the state changes. The kernel's value check closes the gap where the state could change between a thread deciding to wait and entering the kernel.

On Linux the Go runtime can use futex-backed thread waits for contended runtime locks. Other platforms use their own primitives. A G that parks in `sendq` or `recvq` is waiting for a channel operation through the Go scheduler. That park does not itself require a futex syscall per waiter. [Futex-backed runtime waits](https://go.dev/src/runtime/lock_futex.go) · [Linux futex](https://man7.org/linux/man-pages/man2/futex.2.html) · [Go scheduler](https://go.dev/src/runtime/proc.go)

### Synchronization and deadlocks (Part 2)

| Aspect | Explanation |
| --- | --- |
| Application-level synchronization | A channel operation coordinates communication without the caller taking a mutex around the send or receive. Mutable state shared outside that communication still needs an ownership or synchronization rule. |
| Internal locking | The runtime uses its mutex, atomic operations, and platform-specific thread waits. It parks goroutines separately when the channel operation cannot proceed. |
| Deadlocks | Goroutines can wait in a cycle, or an operation can wait for a counterpart that never arrives. The runtime reports a fatal deadlock when it detects that the program cannot make progress. A stuck subset of goroutines can go unnoticed while other work continues. |
| Avoiding deadlocks | Match sends and receives, decide who closes the channel, and give cancellable operations a way to exit. A buffer absorbs temporary imbalances up to its capacity. |

### Examples from the articles

**Unbuffered handoff.** Part 1's example also completes a send that would stay blocked without a receiver, as illustrated by Part 2. If the send arrives first, its waiter goes into `sendq`. If the receive arrives first, its waiter goes into `recvq`.

```go
ch := make(chan int)
go func() {
       ch <- 42
}()
fmt.Println(<-ch) // 42
```

**Closed buffer.** This extends Part 1's comma-ok example to show both receive outcomes after close.

```go
ch := make(chan int, 1)
ch <- 42
close(ch)
v, ok := <-ch
fmt.Println(v, ok) // 42 true
v, ok = <-ch
fmt.Println(v, ok) // 0 false
```

**Missing receiver.** Run this Part 1 example on its own. The main goroutine cannot finish the send and there is no other goroutine to receive.

```go
func main() {
       ch := make(chan int)
       ch <- 1 // fatal error: all goroutines are asleep - deadlock!
}
```

**Nonblocking send.** Part 2's `select` pattern lets the caller decide what to do when a send would block. A send to a closed channel can still panic. Repeating this in a tight loop can consume CPU.

```go
func trySend(ch chan<- int, val int) bool {
       select {
       case ch <- val:
               return true
       default:
               return false
       }
}
```

### Performance and measurement

| Pattern | What to watch |
| --- | --- |
| Bursty producers | A buffer absorbs bursts up to its capacity and can reduce parking. Measure queueing latency and memory use as capacity grows. |
| Unbuffered handoffs | Each send needs a matching receive. Use this when the rendezvous is part of the protocol. |
| Large elements | Channels copy element values. Pointers or identifiers can reduce copying, with tradeoffs in allocation, GC, and ownership of mutable state. |
| Many goroutines using one channel | Shared lock and cache-line contention can limit throughput. Measure operation latency, throughput, blocking time, and goroutine count across realistic loads and `GOMAXPROCS` settings. Block profiles and execution traces can help locate waits. |

### Further reading

- [Part 1 — The Low-Level Truth About Go Channels](https://medium.com/@kanishks772/the-low-level-truth-about-go-channels-what-happens-beneath-34537054e92b)
- [Part 2 — Go Channels Are Not Lock-Free, Just Well-Hidden](https://medium.com/@kanishks772/part-2-go-channels-are-not-lock-free-just-well-hidden-145b8b8f9e44)
- [The Go memory model — channel communication](https://go.dev/ref/mem#chan)
