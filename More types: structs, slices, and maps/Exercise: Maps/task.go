package main

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/tour/wc"
)

// Implement WordCount. Return freq map of each “word” in string s.

// To split string into words, use strings.Fields(s), which splits
// on any whitespace (spaces, tabs, newlines) and ignores extra leading,
// trailing, or consecutive spaces.

// Use strings.Split(s, sep) only to split on a specific delimiter
// (like commas) and preserve empty entries:
// csv := "a,b,,c"
// parts := strings.Split(csv, ",") // ["a", "b", "", "c"]

func WordCount(s string) map[string]int {
	freq := make(map[string]int)
	words := strings.Fields(s)
	// words := strings.Split(s, " ") <-- may also use
	for _, word := range words {
		freq[word]++
	}
	return freq
}

func main() {
	wc.Test(WordCount)

	// To be case-insensitive, use strings.ToLower(s)
	// To ignore punctuation, use:

	// func FieldsFunc(s string, f func(rune) bool) []string
	// splits string based on return values of function f

	// Ex: Split lowercase version of s by all chars that aren't letters/numbers.
	s := strings.ToLower("Hello, World! 123")
	words := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	fmt.Println(words) // [hello world 123]
}

// Handy unicode Functions

// unicode.IsLetter(r) — any Unicode letter (a–z, A–Z, é, 漢, etc.)
// unicode.IsDigit(r) — decimal digits (0–9)
// unicode.IsNumber(r) — digits plus other numeric characters (0–9, Ⅳ, ¾)
// unicode.IsSpace(r) — whitespace (' ', '\t', '\n', '\r')
// unicode.IsPunct(r) — punctuation marks (., ,, !, ?, -, etc.)
