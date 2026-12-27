package main

import (
	"fmt"
	"io"
	"strings"
)

io.Reader interface has Read() method:

func (T) Read(b []byte) (n int, err error)

Read() populates the given byte slice with data and returns the number of bytes
populated and an error value. It returns io.EOF error when the stream ends.

func main() {
	r := strings.NewReader("Hello, Reader!")

	b := make([]byte, 8)

infinite for {} loop that reads "Hello, Reader!" (14 bytes total)
in chunks of up to 8 bytes, till err == io.EOF breaks out of loop.

strings.Reader remembers its current read position internally. Each call to r.Read(b)
advances that position till no bytes left:
• Loop 1: Reads first 8 bytes ("Hello, R"). Returns n = 8, err = nil.
• Loop 2: Reads remaining 6 bytes ("eader!"). Returns n = 6, err = nil.
• Loop 3: Reaches end of string. Returns n = 0, err = io.EOF →
if err == io.EOF { break } exits loop.

	for {
		// Read() implements io.Reader interface
		n, err := r.Read(b)
		fmt.Printf("n = %v err = %v b = %v\n", n, err, b)
		fmt.Printf("b[:n] = %q\n", b[:n])
		if err == io.EOF {
			break
		}
	}
}

Output:

n = 8 err = <nil> b = [72 101 108 108 111 44 32 82]
b[:n] = "Hello, R"
n = 6 err = <nil> b = [101 97 100 101 114 33 32 82]
b[:n] = "eader!"
n = 0 err = EOF b = [101 97 100 101 114 33 32 82]
b[:n] = ""

Why print b[:n] instead of b?

r.Read(b) overwrites b starting at index 0, without clearing leftover bytes from previous loops.
Since b := make([]byte, 8) is reused across every loop iteration:

• After loop 1 (n = 8): b holds ['H', 'e', 'l', 'l', 'o', ',', ' ', 'R'] ("Hello, R")
• After loop 2 (n = 6): Only b[0] to b[5] get overwritten with "eader!"
b[6] and b[7] still contain ' ' and 'R' from first read!
	• Printing b[:n] (b[:6]) slices only the 6 newly read bytes: "eader!"
	• Printing b (all 8 bytes) would print stale garbage at end: "eader! R"
• After loop 3 (n = 0): b[:0] is empty "", whereas b would still print "eader! R"

Key Interview Rule for io.Reader

• Always slice b[:n] before checking err: In real network or file reads, r.Read(b) can return both valid bytes (n > 0) and an error (like io.EOF on the final chunk) in the same call. Processing b[:n] first ensures you never drop trailing bytes or read stale buffer data.
