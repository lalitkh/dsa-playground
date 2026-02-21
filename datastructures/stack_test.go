package datastructures

import (
	"testing"
)

func TestArrayStackPushPop(t *testing.T) {
	stack := NewArrayStack(5)

	if err := stack.Push(10); err != nil {
		t.Errorf("Push failed: %v", err)
	}
	if err := stack.Push(20); err != nil {
		t.Errorf("Push failed: %v", err)
	}
	if err := stack.Push(30); err != nil {
		t.Errorf("Push failed: %v", err)
	}

	val, err := stack.Pop()
	if err != nil {
		t.Errorf("Pop failed: %v", err)
	}
	if val != 30 {
		t.Errorf("Expected 30, got %d", val)
	}

	val, err = stack.Pop()
	if err != nil {
		t.Errorf("Pop failed: %v", err)
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}
}

func TestArrayStackOverflow(t *testing.T) {
	stack := NewArrayStack(2)

	stack.Push(10)
	stack.Push(20)
	err := stack.Push(30)

	if err == nil {
		t.Error("Expected overflow error, got nil")
	}
}

func TestArrayStackUnderflow(t *testing.T) {
	stack := NewArrayStack(5)

	_, err := stack.Pop()
	if err == nil {
		t.Error("Expected underflow error, got nil")
	}
}

func TestArrayStackPeek(t *testing.T) {
	stack := NewArrayStack(5)
	stack.Push(10)
	stack.Push(20)
	stack.Push(30)

	val, err := stack.Peek(1)
	if err != nil {
		t.Errorf("Peek failed: %v", err)
	}
	if val != 30 {
		t.Errorf("Expected 30, got %d", val)
	}

	val, err = stack.Peek(2)
	if err != nil {
		t.Errorf("Peek failed: %v", err)
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}
}

func TestLinkedListStackPushPop(t *testing.T) {
	stack := NewLinkedListStack()

	stack.Push(10)
	stack.Push(20)
	stack.Push(30)

	val, err := stack.Pop()
	if err != nil {
		t.Errorf("Pop failed: %v", err)
	}
	if val != 30 {
		t.Errorf("Expected 30, got %d", val)
	}

	val, err = stack.Pop()
	if err != nil {
		t.Errorf("Pop failed: %v", err)
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}

	val, err = stack.Pop()
	if err != nil {
		t.Errorf("Pop failed: %v", err)
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}
}

func TestLinkedListStackEmpty(t *testing.T) {
	stack := NewLinkedListStack()

	if !stack.IsEmpty() {
		t.Error("New stack should be empty")
	}

	stack.Push(10)
	if stack.IsEmpty() {
		t.Error("Stack should not be empty after push")
	}

	stack.Pop()
	if !stack.IsEmpty() {
		t.Error("Stack should be empty after popping all elements")
	}
}

func BenchmarkArrayStackPush(b *testing.B) {
	stack := NewArrayStack(b.N)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stack.Push(i)
	}
}

func BenchmarkLinkedListStackPush(b *testing.B) {
	stack := NewLinkedListStack()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stack.Push(i)
	}
}
