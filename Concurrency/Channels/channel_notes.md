# Go Channel Notes

## 1. Core Basics & Memory

* **Creation:** Channels must be created before use (`ch := make(chan int)`), just like maps and slices.
* **Reference Type:** The Go runtime represents a channel value as a pointer to an `hchan` struct. Passing the channel to a function copies the channel pointer, so caller/callee share the same underlying channel. Sending `ch <- v` transfers a copy of v based on channel’s element type. If that value has pointers, the data they point to remains shared.
* **Zero Value:** The zero value of an uninitialized channel is `nil`.
* **Synchronization (open channels):**
  - UNBUFFERED: A send and a receive must rendezvous. Whichever arrives first waits for the other.
  - BUFFERED: A send can proceed if a receiver is waiting or buffer has room (not full). A receive can proceed if the buffer contains a value. Otherwise, the operation blocks.

---

## 2. Send & Receive Syntax

```go
ch <- v   // SEND: Put v into ch (waits for a receiver or free slot on an open channel)
v := <-ch // RECEIVE: Pull a value from ch into v. (Blocks till a value is ready. Returns zero value if ch is closed and drained)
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

From Rob Pike's fan-in pattern (merging multiple input channels into 1 output channel: https://go.dev/talks/2012/concurrency.slide#27), `ch2 <- <-ch1` receives first, then sends. Either step can block:

1. `val := <-ch1` — Receive from `ch1`, waiting if needed.
2. `ch2 <- val` — Send `val` to `ch2`, waiting if needed.

> **Interview Gotcha:** `ch2 <- <-ch1` skips the comma-ok check (`val, ok := <-ch1`). Once `ch1` is closed and drained, every "receive" returns a zero value immediately. The loop keeps forwarding zeros as long as `ch2` accepts them.

---

## 4. Unbuffered vs. Buffered Channels

* **Unbuffered (**`make(chan int)`**):** Has no buffer. Every successful "send" must rendezvous with a "receive." The first arrival waits if its counterpart has yet to arrive.
* **Buffered (**`make(chan int, N)`**):** Holds up to `N` items in a queue. While open, "sends" wait when buffer is full and "receives" wait when it is empty.

---

## 5. Channel Behavior Reference (Table 12-1, *Learning Go (2nd Ed)*)

| Operation                 | Unbuffered, Open          | Unbuffered, Closed                                                                            | Buffered, Open                             | Buffered, Closed                                                                    | `nil` Channel      |
| :------------------------ | :------------------------ | :-------------------------------------------------------------------------------------------- | :----------------------------------------- | :---------------------------------------------------------------------------------- | :----------------- |
| **Send** (`ch <- v`)      | Blocks till item received | **PANIC**                                                                                     | Blocks if full                             | **PANIC**                                                                           | **Blocks forever** |
| **Receive** (`v, ok := <-ch`) | Blocks till item sent     | Returns zero value and `ok == false` | Blocks if empty                            | Returns queued values with `ok == true`, then zero values with `ok == false` | **Blocks forever** |
| **Close** (`close(ch)`)   | Succeeds                  | **PANIC**                                                                                     | Succeeds (buffered values remain readable) | **PANIC**                                                                           | **PANIC**          |

### Interview Terminology Tip

* Always say **"blocks"** (for an open channel waiting on another goroutine) and **"blocks forever"** (for a `nil` channel) rather than casual words like "pauses" or "hangs".
* Use `v, ok := <-ch` to tell if a zero value came from an actual send (`ok == true`) or a closed, drained channel (`ok == false`).

---

## 6. The Channel Header and Its Queues

The Go runtime stores each channel's state in an `hchan` struct. It tracks buffered values, waiting senders and receivers, and whether the channel is closed. An internal mutex protects that state. [Part 1](https://medium.com/@kanishks772/the-low-level-truth-about-go-channels-what-happens-beneath-34537054e92b) · [Go runtime source](https://go.dev/src/runtime/chan.go)

Both buffered and unbuffered channels have a mutex and 2 wait queues, `recvq` and `sendq`. Buffered channels also have a circular queue of values.

### The `hchan` struct

This simplified layout shows fields to know for an interview. A nil channel has no `hchan` at all.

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

| Field      | Role                                                                                                                                                                            |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `qcount`   | # of values in buffer now. (Unbuffered channel: 0) |
| `dataqsiz` | # of values the buffer can hold. (Unbuffered: 0) |
| `buf`      | Pointer to backing storage when the buffer has storage. |
| `elemsize` | Size of a channel element (bytes). |
| `closed`   | `0` (open), `1` (closed). After close, `v, ok := <-ch` returns buffered values with `ok == true`. If channel is empty, it returns element type’s zero value with `ok == false`. |
| `sendx`    | Next write index when the buffer has room. |
| `recvx`    | Next read index when the buffer has a value. |
| `recvq`    | Queue of waiting receiver goroutines. |
| `sendq`    | Queue of waiting sender goroutines. |
| `lock`     | Mutex that protects the channel's state. |

### Circular buffer

A circular buffer uses a fixed array. A buffered write advances `sendx` and +1 to `qcount`. An ordinary buffered read advances `recvx` and -1 from `qcount`. Each index wraps to 0 after the last slot. The other values stay in their slots.

```text
                   wrap from slot 1 to slot 0
                 +-----------------------------+
                 v                             |
            +--------+         +--------+      |
            | slot 0 | ------> | slot 1 | -----+
            +--------+         +--------+
```

Part 1's capacity-two example starts with `ch := make(chan int, 2)`.

| Operation      | Slot 0 | Slot 1 | `sendx` | `recvx` | `qcount` | FIFO order | Why                                                                                                      |
| -------------- | ------ | ------ | ------: | ------: | -------: | ---------- | -------------------------------------------------------------------------------------------------------- |
| Start          | ·      | ·      | 0       | 0       | 0        | empty      | Both indices start at slot 0.                                                                            |
| Send 10        | 10     | ·      | 1       | 0       | 1        | 10         | Write slot 0. Advance `sendx` to 1.                                                                      |
| Send 20        | 10     | 20     | 0       | 0       | 2        | 10, 20     | Write slot 1. Wrap `sendx` to 0. Buffer full.                                                            |
| Try to send 30 | 10     | 20     | 0       | 0       | 2        | 10, 20     | Buffer full. The sender parks in `sendq`.                                                                |
| Receive 10     | 30     | 20     | 1       | 1       | 2        | 20, 30     | Read 10 from slot 0 and refill it with the waiting sender's 30. Both indices advance. Buffer stays full. |
| Receive 20     | 30     | ·      | 1       | 0       | 1        | 30         | Read slot 1. Wrap `recvx` to 0.                                                                          |
| Receive 30     | ·      | ·      | 1       | 1       | 0        | empty      | Read slot 0. Advance `recvx` to 1.                                                                       |

In the table, both indices are 0 at the start and again after sending 20. Use `qcount` to tell empty (0) from full (2). An unbuffered channel has no value slots.

### `sendq`, `recvq`, and `sudog`

Each entry of `sendq` and `recvq` wait queues is a `sudog` wait record. It contains a pointer to the waiting goroutine and can also contain a pointer to the value being sent or destination for a received value.

The goroutines stay parked until another operation on the channel makes them runnable.

Unbuffered channels have both wait queues. If a sender arrives first, it joins `sendq` and parks. A receiver that arrives later takes the value directly from that sender and makes it runnable. If the receiver arrives first, it joins `recvq` and the sender performs the handoff when it arrives.

| Name | What it holds |
| --- | --- |
| `sendq` | Senders waiting for a receiver or a buffer slot. |
| `recvq` | Receivers waiting for a value. |
| `sudog` | A wait record that links an operation to its goroutine and can point to the value being sent or the place to receive it. |

## 7. Send, Receive, Close, and Select

### Send to channel (ch <- v)

If channel closed, PANIC.

```go
func main() {
	ch := make(chan int, 1)
	close(ch)
	ch <- 42 // panic: send on closed channel
}
```

The send panics even though the buffer has room. Closing signals that all sends are finished.

If channel is nil, block forever:

```go
func main() {
	var ch chan int // zero value is nil
	ch <- 1            // blocks forever
} // fatal error: all goroutines are asleep - deadlock!
```

**Missing receiver.** The send blocks and Go runtime reports a fatal deadlock, since nothing can receive.

```go
func main() {
	ch := make(chan int)
	ch <- 1
} // fatal error: all goroutines are asleep - deadlock!
```

If channel open and not nil:

1. **Acquire channel lock**
2. **Is a receiver is waiting** in `recvq`?

- If YES, wake receiver and directly send off value.

**3. If buffer has space**, enqueue value in buffer. Advance `sendx`

**4. If no buffer space AND no waiting receiver**, sender blocks: put sender to sleep (park goroutine in `sendq`)

**5. Release channel lock**

#### In "Direct Handoff" case (unbuffered channel):

```go
ch := make(chan int)
go func() {
	ch <- 42
}()
fmt.Println(<-ch) // 42
```

- Sender (`ch <- 42`) arrives first and locks channel, but no waiting receiver.
- Go scheduler parks/pauses sender in `sendq`, then unlocks channel.
- Later receiver (`<-ch`) arrives, locks channel, dequeues sender, copies 42 into its receive destination.
- Go runtime unlocks channel and makes sender runnable.
- Scheduler resumes the sender. The send operation finishes and continues to next statement, if there is one.

### Receive from channel (<-ch)

If channel is nil, block forever.

```go
func main() {
	var ch chan int // zero value is nil
	<-ch            // blocks forever
} // fatal error: all goroutines are asleep - deadlock!
```

If channel open:

1. **Lock channel**
2. **If a sender is waiting** in `sendq`, wake sender and (for unbuffered channel) get its value directly. For full buffer, receiver takes oldest buffered value. The waiting sender’s value fills the freed slot.
3. **If buffer has values**, read value and advance `recvx`
4. **If no value in buffer AND no waiting sender**, receiver blocks: put receiver to sleep (park goroutine in `recvq`)
5. **Release channel lock**

#### In "Direct Handoff" case (unbuffered channel):

```go
ch := make(chan int)
go func() {
	ch <- 42
}()
fmt.Println(<-ch) // 42
```

- Receiver (`<-ch`) arrives first and locks channel, but no waiting sender.
- Go scheduler parks/pauses the receiver in `recvq` and unlocks channel.
- Later, the sender (`ch <- 42`) arrives, locks channel, dequeues receiver, and copies `42` into its receive destination.
- Go runtime unlocks the channel and makes the receiver runnable.
- Scheduler resumes the receiver. The receive operation returns `42`, and the receiver continues executing.

#### If receive AFTER closing channel:

```go
ch := make(chan int, 1)
ch <- 42
close(ch)
v, ok := <-ch
fmt.Println(v, ok) // 42 true <-- if channel closed, receive gets value, ok == true.
v, ok = <-ch
fmt.Println(v, ok) // 0 false <-- if channel closed, receive gets zero value, ok == false
```

#### Receive for synchronization

Using `<-ch` on its own line is OK when you only need to know that an event happened. It waits for the receive and discards the value.

```go
done := make(chan struct{})
go func() {
    fmt.Println("Work finished")
    close(done)
}()
<-done // Wait for the worker's completion signal.
```

### Closing channel

```go
close(ch)
val, ok := <-ch
```

- If channel is nil or already closed, PANIC.
- If channel open:
  - For buffered channel: `v, ok := <-ch` returns buffered values with `ok == true`. If channel empty, returns zero value with `ok == false`.
  - All blocked receivers are unblocked (waiters become runnable. The Go scheduler decides when they actually run.)
  - All blocked senders become runnable. Their sends panic when they resume.
    - **To prevent this panic, close a channel only after all senders have finished sending.** A sole sender can close it after its last send. With multiple senders, have a coordinator wait for them with a `sync.WaitGroup`, then close channel. If a receiver may stop early, give senders a separate cancellation signal, like `ctx.Done()`, and let them select between sending and cancellation. Then wait for them to exit before closing channel.

On the main send/receive paths, Go checks whether channel is closed while holding the channel lock.

- **Send:** If closed, Go unlocks channel and PANICS.
- **Receive:** If closed, Go returns any remaining buffered values with `ok == true`. Once buffer is empty, it returns the element type’s zero value with `ok == false`.

**How to Know When to Close a Channel (3 Rules)**

1. **Only the sender closes:** Never close a channel from receiver side (sending on a closed channel causes a runtime panic).
2. **Only close when receiver must know "no more data is coming":** Specifically, when the receiver uses `for v := range ch` or checks `v, ok := <-ch` to detect termination.
3. **You don't *have* to close a channel when done:** Unlike files or network sockets, Go's garbage collector reclaims unclosed channels once no goroutines reference them—as long as no goroutine is stuck waiting on them.

### Select

`select` introduces non-determinism:

```go
select {
case ch1 <- 1:
    fmt.Println("Sent to ch1")
case v := <-ch2:
    fmt.Println("Received from ch2:", v)
default:
    fmt.Println("Nothing ready")
}
```

- Checks each case in turn. If one is ready, executes it.
- If several cases are ready, Go picks one at random to run. A case can still starve over repeated calls.
- Otherwise, executes `default` or blocks.

#### Give one case higher priority (nested select)

Check a high-priority case by itself first. Here, an already-closed `done` channel takes priority over a ready job.

```go
func nextJob(done <-chan struct{}, jobs <-chan string) (string, bool) {
    select {
    case <-done:
        return "", false
    default:
        select {
        case <-done:
            return "", false
        case job, ok := <-jobs:
            return job, ok
        }
    }
}
```

The outer `default` runs only if `done` is unready at the first check. The inner `select` then waits for either case. If `done` closes after first check and both inner cases are ready, Go may pick either one.

## 8. Parking, Wakeups, and the Go Scheduler

If a channel operation blocks, Go parks goroutine:

- Saves goroutine’s state
- Adds it to `sendq` or `recvq` queue
- Parks it with `gopark()`
- Suspends it — it no longer runs

When the other party (sender or receiver) becomes available:

- The goroutine is dequeued
- It is marked runnable
- The scheduler (`runtime.schedule()`) eventually resumes it

Core idea: **A blocked channel operation parks the goroutine. Its OS thread can run other goroutines.**

A buffer can absorb a burst up to its capacity. A busy channel can still become a bottleneck when many goroutines contend for its lock.

### Further reading

- [Part 1 — The Low-Level Truth About Go Channels](https://medium.com/@kanishks772/the-low-level-truth-about-go-channels-what-happens-beneath-34537054e92b)
- [Part 2 — Go Channels Are Not Lock-Free, Just Well-Hidden](https://medium.com/@kanishks772/part-2-go-channels-are-not-lock-free-just-well-hidden-145b8b8f9e44)
- [Go runtime channel source](https://go.dev/src/runtime/chan.go)
