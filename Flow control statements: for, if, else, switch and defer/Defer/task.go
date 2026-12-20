package main

// import "fmt"

// "defer" statement delays running a function till AFTER its surrounding function returns,
// often to clean up something. The deferred call's arguments are evaluated immediately.

// func main() {
// 	  defer fmt.Println("world")
// 	  fmt.Println("hello")

// }
// 	hello
// 	world

// Ex: We want to create a file, write to it, then close it when done.
import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "defer.txt")
	// path is temp folder: /var/folders/_5/q1ht2yln4nv8x55h7n435hh80000gn/T/defer.txt
	f := createFile(path)

	// After createFile() gets file object f, defer both deleteFile() and closeFile().
	// closeFile() runs first, after enclosing function main() ends, after writeFile().
	// deleteFile() runs second.
	// Deferred calls run in LIFO order, a stack.
	defer deleteFile(path) // Runs 2nd
	defer closeFile(f)     // Runs 1st
	writeFile(f)
}

func createFile(path string) *os.File {
	fmt.Printf("creating file %s\n", path)
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	return f
}

func writeFile(f *os.File) {
	fmt.Println("writing to file")
	fmt.Fprintln(f, "data")
}

func closeFile(f *os.File) {
	fmt.Println("closing file")
	err := f.Close()
	if err != nil {
		panic(err)
	}
}

func deleteFile(path string) {
	fmt.Printf("deleting file %s\n", path)
	err := os.Remove(path)
	if err != nil {
		panic(err)
	}
}

// creating file /var/folders/_5/q1ht2yln4nv8x55h7n435hh80000gn/T/defer.txt
// writing to file
// closing file
// deleting file /var/folders/_5/q1ht2yln4nv8x55h7n435hh80000gn/T/defer.txt
