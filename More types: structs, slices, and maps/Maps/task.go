// Plus examples from https://gobyexample.com/maps
package main

import (
	"fmt"
	"maps"
	"slices"
)

type Vertex struct {
	Lat, Long float64
}

// var m map[string]Vertex

// Create new map with all keys/values in 1 line. Don't use make()!
// m := map[string]int{"foo": 1, "bar": 2}

// Make empty map with: make(map[key_type]val_type)

// The zero value of a map is nil. A nil map has no keys, nor can keys be added.
// make() returns a map of the given type, initialized and ready for use.

func main() {
	m := make(map[string]Vertex)
	m["Bell Labs"] = Vertex{40.68433, -74.39967}
	fmt.Println(m["Bell Labs"]) // {40.68433 -74.39967}

	m2 := map[string]Vertex{
		// If top-level type is just a type name, you can omit it from the elements of the literal.
		// Don't need to write Vertex{40.68433, -74.39967}, Vertex{37.42202, -122.08408} here:
		"Bell Labs": {40.68433, -74.39967},
		"Google":    {37.42202, -122.08408},
	}
	fmt.Println(m2) // map[Bell Labs:{40.68433 -74.39967} Google:{37.42202 -122.08408}]

	m3 := make(map[string]int)
	m3["Answer"] = 42
	fmt.Println("value:", m3["Answer"]) // value: 42
	m3["Answer"] = 48
	fmt.Println("value:", m3["Answer"]) // value: 48

	// Delete element: delete(m, key)
	delete(m3, "Answer")
	fmt.Println("value:", m3["Answer"]) // value: 0	<--- shows zero value if not there

	// Check if key is there with "val, ok = m[key]"
	v, ok := m3["Answer"]
	fmt.Println("Value:", v, "Present?", ok) // Value: 0 Present? false

	m4 := make(map[string]int)
	m4["k1"] = 7
	m4["k2"] = 13
	fmt.Println(m4) // map[k1:7 k2:13]

	fmt.Println(m4["k3"])        // 0  <--- "k3" key doesn't exist
	fmt.Println("len:", len(m4)) // len: 2

	clear(m4)       // delete ALL key/value pairs from map
	fmt.Println(m4) // map[]

	// Create new map with all keys/values in 1 line
	m5 := map[string]int{"foo": 1, "bar": 2}
	fmt.Println(m5) // map[bar:2 foo:1]

	m6 := map[string]int{"foo": 1, "bar": 2}

	// "maps" package has useful functions:

	// Check 2 maps are equal
	if maps.Equal(m5, m6) {
		fmt.Println("m5 == m6") // m5 == m6
	}

	// To merge two maps, use maps.Copy(dst, src), which copies all key-value pairs
	// from src into dst and overwrites any duplicate keys in dst with src's values.

	// Merge m8 into m7 in place. Overwrites m7's duplicate "b" key with m8's "b" key.
	m7 := map[string]int{"a": 1, "b": 2}
	m8 := map[string]int{"b": 20, "c": 3}

	maps.Copy(m7, m8) // Mutates m7; "b" becomes 20
	fmt.Println(m7)   // map[a:1 b:20 c:3]

	// ****************** Looping over maps ******************

	// 1. Iterating Over Both Keys and Values (Most Common)

	// Use 2 loop variables (k, v) to read every entry in the map
	scores := map[string]int{"alice": 92, "bob": 85, "cara": 98}

	total := 0
	for name, score := range scores {
		fmt.Printf("%s: %d\n", name, score)
		total += score
	}

	// 2. Iterating Over Keys Only (Collecting or Checking Keys)

	// Omit second variable (for k := range m) when you only need the keys,
	// like extracting keys into a slice so you can sort them
	// (Go randomizes map iteration order):

	var keys []string
	for name := range scores {
		keys = append(keys, name)
	}
	slices.Sort(keys)

	// 3. Iterating Over Values Only

	// Use blank identifier _ for key when keys don't matter:

	for _, score := range scores {
		if score >= 90 {
			fmt.Println("High score:", score)
		}
	}

	// 4. Filtering or Deleting Entries In-Place

	// Unlike many languages where mutating a collection during iteration throws an error,
	// Go allows deleting/updating keys inside a for range loop:

	// Remove everyone with a score below 90
	for name, score := range scores {
		if score < 90 {
			delete(scores, name)
		}
	}

	// 5. Inverting a Map (Swapping Keys and Values)

	// Use range to build a reverse-lookup map when values are unique:

	idToUser := map[int]string{101: "alice", 102: "bob"}
	userToID := make(map[string]int, len(idToUser))

	for id, user := range idToUser {
		userToID[user] = id
	}

	// ******* How to get all keys/all values of map? ********

	// 1. Simplest 1-liners
	m9 := map[string]int{"alice": 92, "bob": 85, "cara": 98}

	// Get all keys as []string
	names := slices.Collect(maps.Keys(m9))
	// names := slices.Sorted(maps.Keys(m)) <-- if want keys in alphabetical/ascending order

	// Get all values as []int
	ages := slices.Collect(maps.Values(m9))

	fmt.Println(names) // [alice bob cara] (order is randomized)
	fmt.Println(ages)  // [92 85 98]

	// 2. Using for ... range Loop

	// All keys
	var keys2 []string
	for k := range m9 {
		keys2 = append(keys2, k)
	}

	// All values
	var vals []int
	for _, v := range m9 {
		vals = append(vals, v)
	}
}
