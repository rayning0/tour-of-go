// See here for much more detail on how Go mutexes work with goroutines under the hood:
// https://github.com/rayning0/go-review/blob/main/dlog/09_goroutines/03_mutex.go

package main

import (
	"fmt"
	"sync"
	"time"
)

// SafeCounter wraps a map with a Mutex so multiple goroutines can read/write safely.
type SafeCounter struct {
	mu sync.Mutex     // Guards access to the map below; must never be copied after first use
	v  map[string]int // Shared map storing counts per string key
}

// Inc safely increments the counter for the given key.
// Must use a pointer receiver (*SafeCounter) so we lock the ORIGINAL mutex, not a copy.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()         // Block until this goroutine acquires exclusive access to c.v
	defer c.mu.Unlock() // Release lock when Inc() returns, so waiting goroutines can proceed
	c.v[key]++          // Critical section: only one goroutine at a time can modify the map
}

// Value safely returns the current counter value for the given key.
// Uses a mutex even for reading to prevent data races while another goroutine writes.
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()         // Wait until no goroutine is actively writing to c.v
	defer c.mu.Unlock() // Guarantee lock is released right after c.v[key] is evaluated and returned
	return c.v[key]
}

func main() {
	// Initialize SafeCounter (mu starts unlocked at its zero value; map must be allocated via make)
	c := SafeCounter{v: make(map[string]int)}

	// Spawn 1,000 concurrent goroutines that all increment the same key ("somekey")
	for i := 0; i < 1000; i++ {
		go c.Inc("somekey") // Go automatically takes &c because Inc has a pointer receiver
	}

	// Crude wait to let all 1,000 goroutines finish before reading the final result
	time.Sleep(time.Second)

	// Safely read and print the final count (expected: 1000)
	fmt.Println(c.Value("somekey"))
}
// Output:
// 1000

<Why Inc() and Value() Must Be Pointer Receivers (*SafeCounter)>

• Never copy a sync.Mutex: If Inc() or Value() had a value receiver (c SafeCounter), Go would copy the entire SafeCounter struct (including "mu") every time the method was called. Each goroutine would end up locking its own private copy of the mutex instead of sharing 1 lock, completely destroying thread safety.

• Even Value() needs a pointer receiver: Though Value() does not modify c.v, it still mutates internal state of c.mu (0 -> 1 -> 0) when locking/unlocking.

<Why Value() Must Lock Mutex Just to Read It>

• Data races happen on concurrent Read + Write: A data race occurs whenever 2 goroutines access the same memory concurrently and at least one of them is writing. Even if Value() only reads, reading c.v[key] while Inc() is writing c.v[key]++ causes a data race.

• Go maps crash on concurrent read/write: Go built-in map is not thread-safe. If a goroutine reads a map while another writes to it (e.g., triggering a map bucket resize), the Go runtime immediately crashes with an unrecoverable fatal error: concurrent map read and map write.

• Memory visibility: Locking c.mu guarantees Value() sees latest flushed writes made by Inc(), not stale CPU cache values.

<Step-by-Step: First 2 Loops of for Loop in main()>

When main() runs c := SafeCounter{v: make(map[string]int)}, c.mu is unlocked (0) and c.v is empty.

Loop i = 0

1. main() executes go c.Inc("somekey").
2. Because Inc() has a pointer receiver, Go implicitly passes &c and schedules Goroutine 1 (G1) onto a runnable queue.
3. main() does not wait for G1 to finish; it immediately advances to i = 1.

Loop i = 1

1. main() executes go c.Inc("somekey") a second time, scheduling Goroutine 2 (G2) with &c.
2. Now G1 and G2 are both active and racing for same &c pointer:
	• Whichever runs c.mu.Lock() first (say, G1): Atomically flips c.mu from 0 to 1, enters the critical section, updates c.v["somekey"] from 0 to 1, and calls c.mu.Unlock() (1 -> 0).
	• The second goroutine (say, G2): Calls c.mu.Lock(), sees c.mu is already 1, spins briefly (or parks in mutex wait queue), and waits until G1 unlocks. Once G1 unlocks, G2 acquires c.mu, reads 1, increments c.v["somekey"] to 2, and unlocks.

__________________________________

Demystifying Go Mutex: How Synchronization Works Under the Hood
https://dev.to/medunes/demystifying-go-mutex-how-synchronization-works-under-the-hood-1ken
A Mutex does NOT work by telling hardware to protect a region of memory. The CPU has no idea what a mutex is.

<2-Phase Strategy>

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
<Analogy: 1 Bathroom Key>

Think of the protected code as a public bathroom that can only hold 1 person.

The Mutex is the 1 key to the bathroom.
Fast Path: You walk up and door is open. You take the key, go in, and lock it.
Slow Path: You arrive and the door is locked. You do not just walk away and come back randomly. You form an orderly queue and wait. When person inside leaves, they give the key directly to the first person in line.
---------------------------
<2 main types of queues used to move goroutines through a sync.Mutex>

Queue Type                            What It Holds                           Purpose

1. Runnable Queues:                   Goroutines ready to run on CPU.         Feeds ready goroutines onto OS threads so they can run code or try locking the mutex.

2. Mutex Wait Queue (FIFO per mutex): Goroutines parked/asleep on that mutex. Holds blocked goroutines off CPU in order till the lock holder calls Unlock().
---------------------------
<Step-by-Step Walkthrough (Multiple Goroutines)>

If G1, G2, G3, and G4 all want to lock mutex and run protected code (x++):

1. G1 grabs the lock (Fast Path). The scheduler pulls G1 from Runnable Queue. G1 calls m.Lock(), flips lock state from 0 to 1 via an atomic CPU instruction (CAS), and starts running x++.

2. G2 fails, spins, and parks (Slow Path). G2 gets CPU time and calls m.Lock(), but sees lock is already 1. After a brief spin hoping G1 finishes quickly, G2 gives up, joins Mutex Wait Queue, and goes to sleep (gopark), freeing its OS thread.

3. G3 and G4 also park. G3 and G4 run before G1 finishes, fail the lock check, and line up behind G2 in Mutex Wait Queue.

4. G1 unlocks and wakes G2. G1 finishes x++ and calls m.Unlock(), setting lock back to 0. Seeing waiters in line, G1 signals Go runtime to pop G2 from Mutex Wait Queue and place it back into a Runnable Queue (goready).

5. G2 runs next. When scheduler picks G2 from Runnable Queue, G2 acquires lock, runs x++, calls m.Unlock(), and wakes G3, repeating cycle until queue is empty. (Note: If a newly arriving goroutine like G5 happens to be on a CPU right when G1 unlocks, G5 can STEAL the lock in Normal Mode unless G2 has waited > 1ms, which triggers Starvation Mode for strict FIFO handoff.)

Step-by-Step Diagram: G1, G2, G3, and G4 Competing for 1 Mutex (x++)

[ STEP 1: G1 Acquires Lock (Fast Path — Atomic CAS 0 -> 1) ]
  Runnable Queue:   [ G2 ] -> [ G3 ] -> [ G4 ]
  Mutex State:      [ LOCKED (1) | Holder: G1 ]  ──► G1 runs x++
  Mutex Wait Queue: (empty)


[ STEP 2: G2 Tries Lock -> Fails -> Spins (~120 ns) -> Parks (Slow Path) ]
  Runnable Queue:   [ G3 ] -> [ G4 ]
  Mutex State:      [ LOCKED (1) | Holder: G1 ]  ──► G1 still running x++
  Mutex Wait Queue: [ G2 (asleep via gopark) ]   <── G2 gives up & yields OS thread


[ STEP 3: G3 and G4 Also Fail & Line Up in FIFO Wait Queue ]
  Runnable Queue:   (empty)
  Mutex State:      [ LOCKED (1) | Holder: G1 ]  ──► G1 finishing x++
  Mutex Wait Queue: [ G2 ] -> [ G3 ] -> [ G4 ]   <── All 3 parked off CPU


[ STEP 4: G1 Calls Unlock() (1 -> 0) & Wakes Head of Queue (goready) ]
  Runnable Queue:   [ G2 (woken up!) ]           <── Popped from wait queue
  Mutex State:      [ UNLOCKED (0) ]             <── (*If newcomer G5 arrives now, G5 can
  Mutex Wait Queue: [ G3 ] -> [ G4 ]                  STEAL lock in Normal Mode unless >1ms!)


[ STEP 5: G2 Runs Next & Repeats Cycle ]
  Runnable Queue:   (empty)
  Mutex State:      [ LOCKED (1) | Holder: G2 ]  ──► G2 acquires lock & runs x++
  Mutex Wait Queue: [ G3 ] -> [ G4 ]             ──► Next: G2 unlocks & wakes G3...

---------------------------
<Normal Mode vs. Starvation Mode>

Normal Mode favors throughput by letting newly arriving goroutines "cut in line," while
Starvation Mode enforces strict FIFO fairness by handing the lock directly to the oldest waiter.

In sync.Mutex, the wait queue is always ordered FIFO, but how a woken goroutine gets the lock changes completely depending on the mode.

Feature            Normal Mode (Default)                                                        Starvation Mode (> 1 ms Wait)

Queue Fairness     Unfair (Skipping allowed): Newcomers can steal lock from woken waiters.      Strictly Fair (FIFO): No cutting in line; waiters get lock in exact queue order.

Lock Handoff       Indirect: Unlock() frees lock + wakes G2, who must race newcomers for it.    Direct: Unlock() passes ownership straight to G2 at head of the wait queue.

Spinning           Enabled: Newcomers spin briefly on the CPU to grab the lock fast.            Disabled: Newcomers skip spinning and go straight to back of wait queue.

Primary Goal       High Throughput: Avoids waiting for context switches when CPUs already hot.  Bounded Tail Latency: Stops parked goroutine from starving indefinitely.
