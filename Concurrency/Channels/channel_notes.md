# Go Channel Notes

## 1. Core Basics & Memory

* **Creation:** Channels must be allocated before use (`ch := make(chan int)`), just like maps and slices.
* **Reference Type:** Passing a channel to a function passes a pointer to the underlying runtime structure.
* **Zero Value:** The zero value of an uninitialized channel is `nil`.
* **Synchronization:** By default, send and receive operations block until the other side is ready, letting goroutines synchronize without explicit locks.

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

Seen in Rob Pike's fan-in pattern (merging multiple input channels into 1 output channel: https://go.dev/talks/2012/concurrency.slide#27), `ch2 <- <-ch1` expands to two blocking steps:

1. `val := <-ch1` — Blocks until `ch1` yields a value.
2. `ch2 <- val` — Blocks until `ch2` accepts `val`.

> **Interview Gotcha:** `ch2 <- <-ch1` skips the comma-ok check (`val, ok := <-ch1`). If `ch1` closes, `<-ch1` immediately returns zero values forever in a tight loop, flooding `ch2`.

---

## 4. Unbuffered vs. Buffered Channels

* **Unbuffered (**`make(chan int)`**):** Has no storage capacity; every send must meet a receive at the exact same time, or the first arrival blocks.
* **Buffered (**`make(chan int, N)`**):** Holds up to `N` items in a queue. Sends only block when the buffer is full; receives only block when the buffer is empty.

---

## 5. Channel Behavior Reference

| Operation                 | Unbuffered, Open          | Unbuffered, Closed                                                                            | Buffered, Open                             | Buffered, Closed                                                                    | `nil` Channel      |
| :------------------------ | :------------------------ | :-------------------------------------------------------------------------------------------- | :----------------------------------------- | :---------------------------------------------------------------------------------- | :----------------- |
| **Receive** (`v := <-ch`) | Blocks till item sent     | Returns zero value (use `v, ok := <-ch` to see if closed) `ok == true (open), false (closed)` | Blocks if empty                            | Drains buffer first; then returns zero value (use `v, ok := <-ch` to see if closed) | **Blocks forever** |
| **Send** (`ch <- v`)      | Blocks till item received | **PANIC**                                                                                     | Blocks if full                             | **PANIC**                                                                           | **Blocks forever** |
| **Close** (`close(ch)`)   | Succeeds                  | **PANIC**                                                                                     | Succeeds (buffered values remain readable) | **PANIC**                                                                           | **PANIC**          |

### Interview Terminology Tip

* Always say **"blocks"** (for an open channel waiting on another goroutine) and **"blocks forever"** (for a `nil` channel) rather than casual words like "pauses" or "hangs".
* Use `v, ok := <-ch` to tell if a zero value came from an actual send (`ok == true`) or a closed channel (`ok == false`).

---

## 6. How Channels Work Under the Hood

*Simplified takeaways from Kanishk's two-part series on Go channel internals:*

### Part 1: What Happens Beneath `<-`

* **The** `hchan` **Struct:** A channel is backed by a runtime struct holding a circular ring buffer (`buf`), read/write indices (`recvx`, `sendx`), item count (`qcount`), a `closed` flag, and two wait queues (`sendq` and `recvq`).
* **Send & Receive Order:** On a send, Go checks for a waiting receiver in `recvq` first (direct handoff), then checks for free buffer space, and finally parks the goroutine in `sendq` if neither is ready. Receives work symmetrically.
* **Parking & Deadlocks:** Blocked goroutines sleep via `gopark()` so the OS thread (`M`) stays free for other work. If every goroutine in the program is asleep, the runtime panics with a deadlock error.
* **Practical Performance:** Send pointers instead of large structs to cut copy overhead, and avoid using a single channel as a global bus where lock contention bottlenecks throughput.

### Part 2: Channels Are Not Lock-Free—Just Well-Hidden

* **Hidden Runtime Mutex:** Channels protect `hchan` with a fast internal runtime lock (not `sync.Mutex`) on every send, receive, and close.
* **Short Spinning Before Parking:** Under certain CPU and scheduler conditions, Go briefly spins on the CPU before calling `gopark()`. Spinning avoids expensive OS kernel sleep/wake syscalls (`futex`) when the other goroutine is about to finish quickly.
* **Why Channels Still Feel Safer:** Even though locks exist underneath, the runtime encapsulates lock acquisition and release, eliminating manual `Unlock()` bugs and deadlocks from out-of-order locking.

### Further Reading

* [Part 1: The Low-Level Truth About Go Channels: What Happens Beneath <-](https://medium.com/@kanishks772/the-low-level-truth-about-go-channels-what-happens-beneath-34537054e92b)
* [Part 2: Go Channels Are Not Lock-Free, Just Well-Hidden](https://medium.com/@kanishks772/part-2-go-channels-are-not-lock-free-just-well-hidden-145b8b8f9e44)
* [Unpacking Go Channels: A Peek Under the Hood](https://dev.to)
* [Go Channels: A Runtime Internals Deep Dive](https://gaborkoos.com)
