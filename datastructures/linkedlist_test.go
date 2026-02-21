package datastructures

import (
	"testing"
)

func TestNewLinkedList(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Empty array", []int{}, []int{}},
		{"Single element", []int{5}, []int{5}},
		{"Multiple elements", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ll := NewLinkedList(tt.input)
			if ll == nil {
				t.Fatal("NewLinkedList returned nil")
			}

			if len(tt.expected) == 0 && ll.Head != nil {
				t.Errorf("Expected empty list, got non-nil head")
			}

			current := ll.Head
			for i, expected := range tt.expected {
				if current == nil {
					t.Fatalf("List ended prematurely at index %d", i)
				}
				if current.Data != expected {
					t.Errorf("At index %d: expected %d, got %d", i, expected, current.Data)
				}
				current = current.Next
			}

			if current != nil {
				t.Errorf("List has more elements than expected")
			}
		})
	}
}

func TestLinkedListCount(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Empty list", []int{}, 0},
		{"Single element", []int{5}, 1},
		{"Multiple elements", []int{1, 2, 3, 4, 5}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ll := NewLinkedList(tt.input)
			count := ll.Count()
			if count != tt.expected {
				t.Errorf("Expected count %d, got %d", tt.expected, count)
			}
		})
	}
}

func TestLinkedListSum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Empty list", []int{}, 0},
		{"Single element", []int{5}, 5},
		{"Multiple elements", []int{1, 2, 3, 4, 5}, 15},
		{"With negatives", []int{-1, 2, -3, 4}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ll := NewLinkedList(tt.input)
			sum := ll.Sum()
			if sum != tt.expected {
				t.Errorf("Expected sum %d, got %d", tt.expected, sum)
			}
		})
	}
}

func BenchmarkLinkedListCreation(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewLinkedList(arr)
	}
}

func BenchmarkLinkedListSum(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	ll := NewLinkedList(arr)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ll.Sum()
	}
}
