package main

import "fmt"

// List is a singly-linked list that holds values of any type.
type List[T any] struct {
	next *List[T]
	val  T
}

func (list *List[T]) Push(v T) {
	// Start cursor at dummy head
	curr := list

	// Walk forward till curr at last node
	for curr.next != nil {
		curr = curr.next
	}

	// Attach new node at end
	curr.next = &List[T]{val: v}
}

func (list *List[T]) AllElements() []T {
	var elems []T
	for curr := list.next; curr != nil; curr = curr.next {
		elems = append(elems, curr.val)
	}
	return elems
}

func main() {
	// (dummy) head node: its own 'val' (0) is unused. Real items start at dummy.next.
	dummy := List[int]{}
	dummy.Push(10)
	dummy.Push(20)
	fmt.Println("Generic Linked List:", dummy.AllElements()) // [10 20]
}
