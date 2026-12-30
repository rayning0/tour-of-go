Goroutines talk to each other by channels. Like maps and slices, channels must be created before use:
ch := make(chan int)

Like maps, channels are reference types. When you pass a channel to a function, you are really passing
a pointer to the channel. Also like maps/slices, the zero value for a channel is nil.

ch <- v    // SEND v to channel ch. Blocks + waits till ch is ready to accept it (a receiver is ready or buffer has space).
v := <-ch  // RECEIVE from channel ch and assign value to v. Blocks + waits till a value is available in ch, then pulls it out.

Easy way to remember:
• ch <- v (Send): You already have the package (v). Must wait for mailbox (ch) to have room or someone to take it.
• v := <-ch (Receive): You already have an empty hand (v). Must wait for a package to show up in the mailbox (ch).


Mostly seen in fan-in concurrency patterns (from Rob Pike Go Concurrency Patterns talk),
where multiple input channels are merged into 1 output channel:

ch2 <- <-ch1 is shorthand way to write:
1. val := <-ch1 // Receive: Blocks until ch1 has a value, then pulls it out.
2. ch2 <- val   // Send: Takes that newly received val and sends it into ch2 (blocking till ch2 is ready to accept it).

Interview Gotcha: Does NOT check if ch1 is closed (no comma-ok).
If ch1 closes, <-ch1 immediately yields zero values in a tight loop, flooding ch2.

ONE-WAY channel function params:
"ch chan<- int" means goroutine only SENDS to channel
"ch <-chan int" means goroutine only RECEIVES from channel


By default, send/receive operations block till the other side is ready. This lets goroutines to synchronize without explicit locks or condition variables.

Unbuffered channels block until both a sender and receiver are ready.
Buffered channels let you send data up to their capacity before blocking.

How Channels Behave
+---------+------------------+--------------------+------------------+----------------------+--------------+
|         | Unbuffered, open | Unbuffered, closed | Buffered, open   | Buffered, closed     | Nil          |
+---------+------------------+--------------------+------------------+----------------------+--------------+
| Receive | Pause until      | Return zero value  | Pause if buffer  | Return a remaining   | Hang forever |
|v := <-ch| something is     | (use comma ok to   | is empty         | value in the buffer; |              |
|         | sent             | see if closed)     |                  | if buffer is empty,  |              |
|         |                  |   v, ok := <-ch    |                  | return zero value    |              |
|         |                  |ok == true (open)   |                  | (use comma ok to see |              |
|         |                  |ok == false (closed)|                  | if closed)           |              |
+---------+------------------+--------------------+------------------+----------------------+--------------+
| Send    | Pause until      | PANIC              | Pause if buffer  | PANIC                | Hang forever |
| ch <- v | something is     |                    | is full          |                      |              |
|         | received         |                    |                  |                      |              |
+---------+------------------+--------------------+------------------+----------------------+--------------+
| Close   | Works            | PANIC              | Works, remaining | PANIC                | PANIC        |
|         |                  |                    | values still     |                      |              |
|         |                  |                    | there            |                      |              |
+---------+------------------+--------------------+------------------+----------------------+--------------+
• "Block" (Official Go term): The standard technical term for a goroutine pausing execution and yielding its OS thread (M) until a channel operation can proceed.
• "Pause" (Temporary block): The author's casual word for blocking on an open channel. It is temporary because another goroutine can wake it up by sending, receiving, or closing the channel.
• "Hang forever" (Permanent block): The author's phrase for blocking on a nil channel, because you can never send to, receive from, or close a nil channel, that goroutine can never wake up.
In a technical interview, always say "blocks" and "blocks forever" instead of "pauses" or "hangs."

Buffered channels buffer a limited number of sends without blocking. If the buffer fills before there are any reads from the channel, a
subsequent write to the channel pauses the sending goroutine until the channel is read.
Just as sending to a channel with a full buffer blocks, receiving from a channel with an empty buffer also blocks.
__________________
How Channels Work Under the Hood

Part 1: The Low-Level Truth About Go Channels: What Happens Beneath <-
https://medium.com/@kanishks772/the-low-level-truth-about-go-channels-what-happens-beneath-34537054e92b
Part 2: Go Channels Are Not Lock-Free, Just Well-Hidden
https://medium.com/@kanishks772/part-2-go-channels-are-not-lock-free-just-well-hidden-145b8b8f9e44
Unpacking Go Channels: A Peek Under the Hood
https://dev.to/shrsv/unpacking-go-channels-a-peek-under-the-hood-2c42
Go Channels: A Runtime Internals Deep Dive
https://blog.gaborkoos.com/posts/2025-08-26-Go-Channels-A-Runtime-Internals-Deep-Dive/
