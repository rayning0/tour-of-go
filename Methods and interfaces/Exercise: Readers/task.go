package main

// Implement a Reader type that emits an infinite stream of the ASCII character 'A'.

// We know io.Reader interface:
// func (T) Read(b []byte) (n int, err error)

import "golang.org/x/tour/reader"

type MyReader struct{}

func (r MyReader) Read(b []byte) (int, error) {
	for i := range b {
		b[i] = 'A'
	}
	return len(b), nil
}

func main() {
	reader.Validate(MyReader{})	// Output: OK!
}

The solution implements io.Reader contract on MyReader so the caller (reader.Validate)
can pull an endless stream of 'A' bytes into whatever buffer slice it hands you.

1. Why is for loop inside Read(), not main()?

• 2 different loops doing 2 different jobs:
	• In "Readers" section (go.dev/tour/methods/21), main() was the consumer. It had a for {}
	loop that repeatedly called r.Read(b) to pull chunks of data until io.EOF.
	• Here, MyReader is the producer. 1 call to Read(b []byte) must fill every slot of the
	caller's slice b with 'A' (for i := range b { b[i] = 'A' }) and tell the caller how many
	bytes were written (return len(b), nil).

• Where is outer for {} loop? Hidden inside reader.Validate(MyReader{})!
Validate allocates a buffer b, calls your Read(b) method in a loop, and checks every
byte in b[:n] is 'A' and n > 0. Since Read always returns len(b), nil (never io.EOF),
it means an infinite stream of 'A's.

2. Why b[i] = 'A' (single quotes) instead of "A" (double quotes)?

• Single quotes ('A') = rune / byte (a single integer, 65): b has type []byte (where
byte is an alias for uint8). Each slot b[i] holds one number (0–255). 'A' is a
character literal whose ASCII value is 65, so Go lets you assign it directly to b[i].

• Double quotes ("A") = string (a 16-byte struct header): "A" is string value, not a
single byte. b[i] = "A" fails to compile with error:
"cannot use "A" (untyped string constant) as byte value in assignment."

3. Why don't we need to change main()?

• Polymorphism via io.Reader: reader.Validate accepts any type that implements
io.Reader (Read([]byte) (int, error)).
• Once you attach "func (r MyReader) Read(b []byte) (int, error)" to MyReader,
MyReader implicitly satisfies io.Reader, so main() can pass MyReader{} directly
into reader.Validate(MyReader{}) without any extra wiring.
