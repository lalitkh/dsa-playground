package algorithms

import (
	"reflect"
	"testing"
)

func TestBubbleSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Empty array", []int{}, []int{}},
		{"Single element", []int{5}, []int{5}},
		{"Already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"Reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"Random order", []int{8, 3, 5, 2, 4, 9, 1}, []int{1, 2, 3, 4, 5, 8, 9}},
		{"With duplicates", []int{3, 1, 4, 1, 5, 9, 2, 6}, []int{1, 1, 2, 3, 4, 5, 6, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			BubbleSort(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, arr)
			}
		})
	}
}

func TestInsertionSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Empty array", []int{}, []int{}},
		{"Single element", []int{5}, []int{5}},
		{"Already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"Reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"Random order", []int{8, 3, 5, 2, 4, 9, 1}, []int{1, 2, 3, 4, 5, 8, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			InsertionSort(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, arr)
			}
		})
	}
}

func TestSelectionSort(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Empty array", []int{}, []int{}},
		{"Single element", []int{5}, []int{5}},
		{"Already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"Reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"Random order", []int{8, 3, 5, 2, 4, 9, 1}, []int{1, 2, 3, 4, 5, 8, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			SelectionSort(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, arr)
			}
		})
	}
}

func BenchmarkBubbleSort(b *testing.B) {
	arr := []int{8, 3, 5, 2, 4, 9, 1, 7, 6}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		BubbleSort(temp)
	}
}

func BenchmarkInsertionSort(b *testing.B) {
	arr := []int{8, 3, 5, 2, 4, 9, 1, 7, 6}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		InsertionSort(temp)
	}
}

func BenchmarkSelectionSort(b *testing.B) {
	arr := []int{8, 3, 5, 2, 4, 9, 1, 7, 6}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		SelectionSort(temp)
	}
}
