package main

import (
	"io"
	"os"
	"strings"
)

// Single Quotes vs. Double Quotes in Go

// • 'A' (Single quotes): An untyped rune constant with the numeric ASCII value 65.
// Since b[i] is byte (an alias for uint8, number from 0-255), Go lets you compare
// b[i] >= 'A' directly as numbers (b[i] >= 65).
// • "A" (Double quotes): A string type. You cannot add 13 to a string ("A" + 13
// will not compile), and converting every byte with string(b[i]) allocates a new
// string in memory on every single character.

// Why Byte Math Works

// Under the hood, ASCII letters are stored as consecutive integers:
// • 'A' = 65, 'B' = 66, ..., 'M' = 77, 'N' = 78, ..., 'Z' = 90
// • 'a' = 97, 'b' = 98, ..., 'm' = 109, 'n' = 110, ..., 'z' = 122

// rot13 shifts a single ASCII letter forward by 13 positions in the 26-letter alphabet.
// Why it works:
//   - A 'byte' is just a numeric uint8 (0-255), and single-quoted characters like 'a'
//     are numeric ASCII literals ('A'=65..'Z'=90, 'a'=97..'z'=122).
//   - Splitting alphabet in half (first 13 vs. last 13 letters) avoids wrapping
//     past 'Z' or 'z': adding 13 to 'A'..'M' lands in 'N'..'Z', and subtracting 13
//     from 'N'..'Z' lands back in 'A'..'M'.
//   - Non-letters (spaces, punctuation) skip both conditions and return unchanged.
func rot13(b byte) byte {
	if ('a' <= b && b <= 'm') || ('A' <= b && b <= 'M') {
		b += 13
	} else if ('n' <= b && b <= 'z') || ('N' <= b && b <= 'Z') {
		b -= 13
	}
	return b
}

// rot13Reader wraps an existing io.Reader to decode its stream on the fly.
// Because it defines Read(bytes []byte) (int, error), it implements io.Reader.
type rot13Reader struct {
	r io.Reader
}

// Read fills 'bytes' with decoded data from the wrapped reader.
//
// Why modifying bytes[i] changes the caller's actual slice:
//   - In Go, everything is passed by value, INCLUDING slices.
//   - But a slice header is a small struct containing {Pointer, Length, Capacity}.
//   - Passing 'bytes' by value copies the header, so 'bytes' inside Read() still
//     points to the EXACT SAME underlying backing array that io.Copy allocated.
//   - Mutating bytes[i] writes directly into that shared backing array.
func (rot rot13Reader) Read(bytes []byte) (n int, err error) {
	// 1. Ask wrapped reader (strings.Reader) to fill the shared backing array
	//    with raw bytes, returning how many bytes were read (n) and any error (e.g., io.EOF).
	n, err = rot.r.Read(bytes)

	// 2. Decode only the n bytes just read (ignoring any unused capacity after n).
	for i := 0; i < n; i++ {
		bytes[i] = rot13(bytes[i])
	}

	// 3. Return n and err so io.Copy knows how many bytes to write and when to stop.
	return n, err
}

func main() {
	// 1. Creates *strings.Reader (which implements io.Reader) holding the scrambled text.
	s := strings.NewReader("Lbh penpxrq gur pbqr!")

	// 2. Wraps 's' inside a rot13Reader struct value.
	r := rot13Reader{s}

	// 3. Why this calls Read():
	//    io.Copy's signature is: func Copy(dst Writer, src Reader) (int64, error).
	//    Because the 2nd parameter is the io.Reader interface, io.Copy has a built-in loop
	//    that creates an internal []byte buffer and repeatedly calls src.Read(buf)
	//    until Read() returns io.EOF, writing each decoded chunk to os.Stdout.
	io.Copy(os.Stdout, &r)
}
