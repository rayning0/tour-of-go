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
