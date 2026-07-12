package datastructures

import "errors"

// ---------------------------------------------------------------------------
// ArrayQueue — a fixed-size, circular-array-backed FIFO queue
// ---------------------------------------------------------------------------

// ArrayQueue implements a queue using a pre-allocated circular slice.
// It has a fixed capacity set at creation time. Enqueue and Dequeue are O(1).
//
// Internal layout (circular buffer):
//
//	data: [ 6 | 8 | 9 | 10 | _ | _ ]
//	        ^front       ^rear
//
// When the rear wraps around:
//
//	data: [ 20 | _ | _ | 10 | 15 | 18 ]
//	         ^rear        ^front
type ArrayQueue struct {
	data  []int // data is the backing circular array that stores queue elements.
	front int   // front is the index of the frontmost element; -1 when empty.
	rear  int   // rear is the index of the rearmost (newest) element; -1 when empty.
	count int   // count is the current number of elements in the queue.
	size  int   // size is the maximum capacity of the queue.
}

// NewArrayQueue creates an empty ArrayQueue with the given fixed capacity.
//
// Time complexity: O(1) (slice allocation is amortized O(1))
func NewArrayQueue(size int) *ArrayQueue {
	return &ArrayQueue{
		data:  make([]int, size),
		front: -1,
		rear:  -1,
		count: 0,
		size:  size,
	}
}

// Enqueue adds element x to the rear of the queue.
// Returns an error if the queue has reached its capacity.
//
// Time complexity: O(1)
func (q *ArrayQueue) Enqueue(x int) error {
	if q.count == q.size {
		return errors.New("queue is full")
	}
	if q.front == -1 {
		// First element: initialise both pointers.
		q.front = 0
	}
	q.rear = (q.rear + 1) % q.size // Advance rear circularly.
	q.data[q.rear] = x             // Place the new element.
	q.count++
	return nil
}

// Dequeue removes and returns the element at the front of the queue.
// Returns an error if the queue is empty.
//
// Time complexity: O(1)
func (q *ArrayQueue) Dequeue() (int, error) {
	if q.count == 0 {
		return -1, errors.New("queue is empty")
	}
	value := q.data[q.front]        // Read the front element.
	q.front = (q.front + 1) % q.size // Advance front circularly.
	q.count--
	if q.count == 0 {
		// Reset pointers when the queue becomes empty.
		q.front = -1
		q.rear = -1
	}
	return value, nil
}

// Peek returns the element at the front of the queue without removing it.
// Returns an error if the queue is empty.
//
// Time complexity: O(1)
func (q *ArrayQueue) Peek() (int, error) {
	if q.count == 0 {
		return -1, errors.New("queue is empty")
	}
	return q.data[q.front], nil
}

// IsEmpty reports whether the queue contains no elements.
func (q *ArrayQueue) IsEmpty() bool {
	return q.count == 0
}

// IsFull reports whether the queue has reached its maximum capacity.
func (q *ArrayQueue) IsFull() bool {
	return q.count == q.size
}

// Size returns the current number of elements in the queue.
func (q *ArrayQueue) Size() int {
	return q.count
}

// ToSlice returns the queue contents as a slice ordered from front to rear.
// This is useful for display and testing purposes.
//
// Time complexity: O(n)
func (q *ArrayQueue) ToSlice() []int {
	result := make([]int, q.count)
	idx := q.front
	for i := 0; i < q.count; i++ {
		result[i] = q.data[idx]
		idx = (idx + 1) % q.size // Walk the circular buffer.
	}
	return result
}

// ---------------------------------------------------------------------------
// LinkedListQueue — a dynamically-sized, linked-list-backed FIFO queue
// ---------------------------------------------------------------------------

// QueueNode represents a single element in a linked-list-based queue.
type QueueNode struct {
	Data int        // Data holds the integer value stored in this node.
	Next *QueueNode // Next points to the node behind this one in the queue.
}

// LinkedListQueue implements a queue using a singly linked list.
// Unlike ArrayQueue it has no fixed capacity — it grows dynamically.
// The front of the queue is the head, and the rear is the tail.
//
// Layout: front -> [6] -> [8] -> [9] -> [10] -> nil
//                                         ^rear
type LinkedListQueue struct {
	front *QueueNode // front points to the frontmost node, or nil when empty.
	rear  *QueueNode // rear points to the rearmost node, or nil when empty.
}

// NewLinkedListQueue creates an empty LinkedListQueue.
func NewLinkedListQueue() *LinkedListQueue {
	return &LinkedListQueue{}
}

// Enqueue adds element x to the rear of the queue.
// A new node is created and linked after the current rear.
//
// Time complexity: O(1)
func (q *LinkedListQueue) Enqueue(x int) {
	newNode := &QueueNode{Data: x}
	if q.rear == nil {
		// First element: both front and rear point to the new node.
		q.front = newNode
		q.rear = newNode
		return
	}
	q.rear.Next = newNode // Link the new node after the current rear.
	q.rear = newNode      // Update the rear pointer.
}

// Dequeue removes and returns the element at the front of the queue.
// Returns an error if the queue is empty.
//
// Time complexity: O(1)
func (q *LinkedListQueue) Dequeue() (int, error) {
	if q.front == nil {
		return -1, errors.New("queue is empty")
	}
	value := q.front.Data   // Read the front element.
	q.front = q.front.Next  // Advance front to the next node; old node is GC'd.
	if q.front == nil {
		q.rear = nil // Queue became empty, reset rear too.
	}
	return value, nil
}

// Peek returns the element at the front of the queue without removing it.
// Returns an error if the queue is empty.
//
// Time complexity: O(1)
func (q *LinkedListQueue) Peek() (int, error) {
	if q.front == nil {
		return -1, errors.New("queue is empty")
	}
	return q.front.Data, nil
}

// IsEmpty reports whether the queue contains no elements.
func (q *LinkedListQueue) IsEmpty() bool {
	return q.front == nil
}

// ToSlice returns the queue contents as a slice ordered from front to rear.
// This is useful for display and testing purposes.
//
// Time complexity: O(n)
func (q *LinkedListQueue) ToSlice() []int {
	var result []int
	current := q.front
	for current != nil {
		result = append(result, current.Data)
		current = current.Next
	}
	return result
}
