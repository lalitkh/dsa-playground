package datastructures

import "errors"

// ---------------------------------------------------------------------------
// ArrayStack — a fixed-size, array-backed LIFO stack
// ---------------------------------------------------------------------------

// ArrayStack implements a stack using a pre-allocated slice.
// It has a fixed capacity set at creation time. Push and Pop are O(1).
//
// Internal layout (top grows rightward):
//
//	data: [ 6 | 8 | 9 | 10 | _ | _ ]
//	              top ──^
type ArrayStack struct {
	data []int // data is the backing array that stores stack elements.
	top  int   // top is the index of the topmost element; -1 when empty.
	size int   // size is the maximum capacity of the stack.
}

// NewArrayStack creates an empty ArrayStack with the given fixed capacity.
//
// Time complexity: O(1) (slice allocation is amortized O(1))
func NewArrayStack(size int) *ArrayStack {
	return &ArrayStack{
		data: make([]int, size),
		top:  -1,
		size: size,
	}
}

// Push adds element x to the top of the stack.
// Returns an error if the stack has reached its capacity.
//
// Time complexity: O(1)
func (s *ArrayStack) Push(x int) error {
	if s.top == s.size-1 {
		return errors.New("stack is full")
	}
	s.top++           // Advance the top pointer.
	s.data[s.top] = x // Place the new element.
	return nil
}

// Pop removes and returns the element at the top of the stack.
// Returns an error if the stack is empty.
//
// Time complexity: O(1)
func (s *ArrayStack) Pop() (int, error) {
	if s.top == -1 {
		return -1, errors.New("stack is empty")
	}
	value := s.data[s.top] // Read the top element.
	s.top--                // Shrink the stack by moving the top pointer down.
	return value, nil
}

// Peek returns the element at the given 1-based position from the top
// without removing it. Position 1 is the topmost element.
// Returns an error if the position is out of range.
//
// Example: stack [6, 8, 9] (top=9) → Peek(1)=9, Peek(2)=8, Peek(3)=6
//
// Time complexity: O(1)
func (s *ArrayStack) Peek(pos int) (int, error) {
	index := s.top - pos + 1 // Convert 1-based position to 0-based index.
	if index < 0 || index > s.top {
		return -1, errors.New("invalid stack position")
	}
	return s.data[index], nil
}

// IsEmpty reports whether the stack contains no elements.
func (s *ArrayStack) IsEmpty() bool {
	return s.top == -1
}

// IsFull reports whether the stack has reached its maximum capacity.
func (s *ArrayStack) IsFull() bool {
	return s.top == s.size-1
}

// Size returns the current number of elements in the stack.
func (s *ArrayStack) Size() int {
	return s.top + 1
}

// ToSlice returns the stack contents as a slice ordered from top to bottom.
// This is useful for display and testing purposes.
//
// Time complexity: O(n)
func (s *ArrayStack) ToSlice() []int {
	result := make([]int, s.top+1)
	for i := 0; i <= s.top; i++ {
		result[i] = s.data[s.top-i] // Reverse order: top element first.
	}
	return result
}

// ---------------------------------------------------------------------------
// LinkedListStack — a dynamically-sized, linked-list-backed LIFO stack
// ---------------------------------------------------------------------------

// StackNode represents a single element in a linked-list-based stack.
type StackNode struct {
	Data int        // Data holds the integer value stored in this node.
	Next *StackNode // Next points to the node below this one in the stack.
}

// LinkedListStack implements a stack using a singly linked list.
// Unlike ArrayStack it has no fixed capacity — it grows dynamically.
// The top of the stack is the head of the linked list.
//
// Layout: top -> [10] -> [4] -> [8] -> [6] -> nil
type LinkedListStack struct {
	top *StackNode // top points to the topmost node, or nil when empty.
}

// NewLinkedListStack creates an empty LinkedListStack.
func NewLinkedListStack() *LinkedListStack {
	return &LinkedListStack{}
}

// Push adds element x to the top of the stack.
// A new node is created and linked in front of the current top.
//
// Time complexity: O(1)
func (s *LinkedListStack) Push(x int) {
	// New node points to the old top, then becomes the new top.
	newNode := &StackNode{Data: x, Next: s.top}
	s.top = newNode
}

// Pop removes and returns the element at the top of the stack.
// Returns an error if the stack is empty.
//
// Time complexity: O(1)
func (s *LinkedListStack) Pop() (int, error) {
	if s.top == nil {
		return -1, errors.New("stack is empty")
	}
	value := s.top.Data  // Read the top element.
	s.top = s.top.Next   // Advance top to the next node; old node is GC'd.
	return value, nil
}

// IsEmpty reports whether the stack contains no elements.
func (s *LinkedListStack) IsEmpty() bool {
	return s.top == nil
}

// Peek returns the element at the top of the stack without removing it.
// Returns an error if the stack is empty.
//
// Time complexity: O(1)
func (s *LinkedListStack) Peek() (int, error) {
	if s.top == nil {
		return -1, errors.New("stack is empty")
	}
	return s.top.Data, nil
}

// ToSlice returns the stack contents as a slice ordered from top to bottom.
// This is useful for display and testing purposes.
//
// Time complexity: O(n)
func (s *LinkedListStack) ToSlice() []int {
	var result []int
	current := s.top
	for current != nil {
		result = append(result, current.Data)
		current = current.Next
	}
	return result
}
