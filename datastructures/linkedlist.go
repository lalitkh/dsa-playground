// Package datastructures provides fundamental data structure implementations
// including linked lists and stacks (both array-based and linked-list-based).
package datastructures

import "fmt"

// Node represents a single element in a singly linked list.
// Each node holds an integer value and a pointer to the next node.
//
// Example layout: [Data: 5 | Next] -> [Data: 10 | Next] -> nil
type Node struct {
	Data int   // Data holds the integer value stored in this node.
	Next *Node // Next points to the subsequent node, or nil if this is the tail.
}

// LinkedList represents a singly linked list with a pointer to the head node.
// All traversal operations begin from Head and follow Next pointers.
type LinkedList struct {
	Head *Node // Head points to the first node, or nil if the list is empty.
}

// NewLinkedList constructs a linked list from a slice of integers.
// Each element in arr becomes a node, preserving the original order.
// Returns an empty LinkedList (Head == nil) if arr is empty.
//
// Time complexity: O(n) where n = len(arr)
// Space complexity: O(n) for the newly allocated nodes
func NewLinkedList(arr []int) *LinkedList {
	if len(arr) == 0 {
		return &LinkedList{}
	}

	// Create the head node from the first element.
	head := &Node{Data: arr[0]}
	current := head

	// Append remaining elements by linking new nodes to the tail.
	for i := 1; i < len(arr); i++ {
		current.Next = &Node{Data: arr[i]}
		current = current.Next
	}

	return &LinkedList{Head: head}
}

// Display prints all node values in order from head to tail, separated by spaces.
// Outputs a newline at the end. Prints nothing (except newline) for an empty list.
//
// Time complexity: O(n)
func (ll *LinkedList) Display() {
	current := ll.Head
	for current != nil {
		fmt.Printf("%d ", current.Data)
		current = current.Next
	}
	fmt.Println()
}

// RecursiveDisplay prints all node values from head to tail using recursion.
// This demonstrates the "process-then-recurse" pattern where each node is
// printed before moving to the next, producing forward-order output.
//
// Time complexity: O(n), Space complexity: O(n) call stack
func (ll *LinkedList) RecursiveDisplay() {
	ll.recursiveDisplayHelper(ll.Head)
	fmt.Println()
}

// recursiveDisplayHelper is the internal recursive worker for RecursiveDisplay.
// It prints the current node's data, then recurses on the next node (head-first).
func (ll *LinkedList) recursiveDisplayHelper(node *Node) {
	if node != nil {
		fmt.Printf("%d ", node.Data) // Print current node before recursing.
		ll.recursiveDisplayHelper(node.Next)
	}
}

// RecursiveReverseDisplay prints all node values from tail to head using recursion.
// This demonstrates the "recurse-then-process" pattern where the recursive call
// happens before printing, effectively reversing the output order.
//
// Time complexity: O(n), Space complexity: O(n) call stack
func (ll *LinkedList) RecursiveReverseDisplay() {
	ll.recursiveReverseDisplayHelper(ll.Head)
	fmt.Println()
}

// recursiveReverseDisplayHelper is the internal recursive worker for RecursiveReverseDisplay.
// It recurses to the end of the list first, then prints on the way back (tail-first).
func (ll *LinkedList) recursiveReverseDisplayHelper(node *Node) {
	if node != nil {
		ll.recursiveReverseDisplayHelper(node.Next) // Recurse first to reach the tail.
		fmt.Printf("%d ", node.Data)                // Print on the way back up the call stack.
	}
}

// Count returns the total number of nodes in the linked list.
// Returns 0 for an empty list.
//
// Time complexity: O(n)
func (ll *LinkedList) Count() int {
	count := 0
	current := ll.Head
	for current != nil {
		count++
		current = current.Next
	}
	return count
}

// Sum returns the sum of all node values in the linked list.
// Returns 0 for an empty list.
//
// Time complexity: O(n)
func (ll *LinkedList) Sum() int {
	sum := 0
	current := ll.Head
	for current != nil {
		sum += current.Data
		current = current.Next
	}
	return sum
}
