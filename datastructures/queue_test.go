package datastructures

import (
	"testing"
)

func TestArrayQueueEnqueueDequeue(t *testing.T) {
	queue := NewArrayQueue(5)

	if err := queue.Enqueue(10); err != nil {
		t.Errorf("Enqueue failed: %v", err)
	}
	if err := queue.Enqueue(20); err != nil {
		t.Errorf("Enqueue failed: %v", err)
	}
	if err := queue.Enqueue(30); err != nil {
		t.Errorf("Enqueue failed: %v", err)
	}

	val, err := queue.Dequeue()
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}

	val, err = queue.Dequeue()
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}
}

func TestArrayQueueOverflow(t *testing.T) {
	queue := NewArrayQueue(2)

	queue.Enqueue(10)
	queue.Enqueue(20)
	err := queue.Enqueue(30)

	if err == nil {
		t.Error("Expected overflow error, got nil")
	}
}

func TestArrayQueueUnderflow(t *testing.T) {
	queue := NewArrayQueue(5)

	_, err := queue.Dequeue()
	if err == nil {
		t.Error("Expected underflow error, got nil")
	}
}

func TestArrayQueuePeek(t *testing.T) {
	queue := NewArrayQueue(5)
	queue.Enqueue(10)
	queue.Enqueue(20)
	queue.Enqueue(30)

	val, err := queue.Peek()
	if err != nil {
		t.Errorf("Peek failed: %v", err)
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}

	// Peek should not remove the element.
	if queue.Size() != 3 {
		t.Errorf("Expected size 3, got %d", queue.Size())
	}
}

func TestArrayQueueCircularWrap(t *testing.T) {
	queue := NewArrayQueue(3)

	queue.Enqueue(10)
	queue.Enqueue(20)
	queue.Enqueue(30)

	// Dequeue two to free space at the front.
	queue.Dequeue() // removes 10
	queue.Dequeue() // removes 20

	// These should wrap around in the circular buffer.
	if err := queue.Enqueue(40); err != nil {
		t.Errorf("Enqueue after wrap failed: %v", err)
	}
	if err := queue.Enqueue(50); err != nil {
		t.Errorf("Enqueue after wrap failed: %v", err)
	}

	expected := []int{30, 40, 50}
	got := queue.ToSlice()
	for i, v := range expected {
		if got[i] != v {
			t.Errorf("Index %d: expected %d, got %d", i, v, got[i])
		}
	}
}

func TestArrayQueueToSlice(t *testing.T) {
	queue := NewArrayQueue(5)
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	got := queue.ToSlice()
	expected := []int{1, 2, 3}
	if len(got) != len(expected) {
		t.Fatalf("Expected length %d, got %d", len(expected), len(got))
	}
	for i, v := range expected {
		if got[i] != v {
			t.Errorf("Index %d: expected %d, got %d", i, v, got[i])
		}
	}
}

func TestLinkedListQueueEnqueueDequeue(t *testing.T) {
	queue := NewLinkedListQueue()

	queue.Enqueue(10)
	queue.Enqueue(20)
	queue.Enqueue(30)

	val, err := queue.Dequeue()
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}

	val, err = queue.Dequeue()
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}

	val, err = queue.Dequeue()
	if err != nil {
		t.Errorf("Dequeue failed: %v", err)
	}
	if val != 30 {
		t.Errorf("Expected 30, got %d", val)
	}
}

func TestLinkedListQueueEmpty(t *testing.T) {
	queue := NewLinkedListQueue()

	if !queue.IsEmpty() {
		t.Error("New queue should be empty")
	}

	queue.Enqueue(10)
	if queue.IsEmpty() {
		t.Error("Queue should not be empty after enqueue")
	}

	queue.Dequeue()
	if !queue.IsEmpty() {
		t.Error("Queue should be empty after dequeuing all elements")
	}
}

func TestLinkedListQueuePeek(t *testing.T) {
	queue := NewLinkedListQueue()
	queue.Enqueue(10)
	queue.Enqueue(20)

	val, err := queue.Peek()
	if err != nil {
		t.Errorf("Peek failed: %v", err)
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}
}

func TestLinkedListQueueToSlice(t *testing.T) {
	queue := NewLinkedListQueue()
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	got := queue.ToSlice()
	expected := []int{1, 2, 3}
	if len(got) != len(expected) {
		t.Fatalf("Expected length %d, got %d", len(expected), len(got))
	}
	for i, v := range expected {
		if got[i] != v {
			t.Errorf("Index %d: expected %d, got %d", i, v, got[i])
		}
	}
}

func BenchmarkArrayQueueEnqueue(b *testing.B) {
	queue := NewArrayQueue(b.N)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queue.Enqueue(i)
	}
}

func BenchmarkLinkedListQueueEnqueue(b *testing.B) {
	queue := NewLinkedListQueue()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queue.Enqueue(i)
	}
}
