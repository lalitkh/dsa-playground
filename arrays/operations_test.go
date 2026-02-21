package arrays

import (
	"reflect"
	"testing"
)

func TestRearrangeArray(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{-1, -1, 6, 1, 9, 3, 2, -1, 4, -1}, []int{-1, 1, 2, 3, 4, -1, 6, -1, -1, 9}},
		{"All present", []int{0, 1, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
		{"None present", []int{5, 6, 7, 8, 9}, []int{-1, -1, -1, -1, -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RearrangeArray(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestRotateClockwise(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{1, 2, 3, 4, 5}, []int{5, 1, 2, 3, 4}},
		{"Single element", []int{1}, []int{1}},
		{"Two elements", []int{1, 2}, []int{2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RotateClockwise(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestRotateClockwiseInPlace(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{1, 2, 3, 4, 5}, []int{5, 1, 2, 3, 4}},
		{"Single element", []int{1}, []int{1}},
		{"Two elements", []int{1, 2}, []int{2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			RotateClockwiseInPlace(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, arr)
			}
		})
	}
}

func TestReverse(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"Single element", []int{1}, []int{1}},
		{"Empty array", []int{}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Reverse(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestReverseInPlace(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"Single element", []int{1}, []int{1}},
		{"Empty array", []int{}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			ReverseInPlace(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, arr)
			}
		})
	}
}

func TestMergeSortedArrays(t *testing.T) {
	tests := []struct {
		name     string
		a        []int
		m        int
		b        []int
		n        int
		expected []int
	}{
		{"Basic case", []int{1, 3, 5, 0, 0, 0}, 3, []int{2, 4, 6}, 3, []int{1, 2, 3, 4, 5, 6}},
		{"Empty b", []int{1, 2, 3}, 3, []int{}, 0, []int{1, 2, 3}},
		{"Empty a", []int{0, 0, 0}, 0, []int{1, 2, 3}, 3, []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := make([]int, len(tt.a))
			copy(a, tt.a)
			MergeSortedArrays(a, tt.m, tt.b, tt.n)
			if !reflect.DeepEqual(a, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, a)
			}
		})
	}
}

func TestFindMaxAverage(t *testing.T) {
	tests := []struct {
		name     string
		arr      []int
		k        int
		expected float64
	}{
		{"Basic case", []int{1, 12, -5, -6, 50, 3}, 4, 12.75},
		{"All same", []int{5, 5, 5, 5, 5}, 3, 5.0},
		{"Negative numbers", []int{-1, -2, -3, -4, -5}, 2, -1.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindMaxAverage(tt.arr, tt.k)
			if result != tt.expected {
				t.Errorf("Expected %.2f, got %.2f", tt.expected, result)
			}
		})
	}
}

func BenchmarkReverseInPlace(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		ReverseInPlace(temp)
	}
}

func BenchmarkRotateClockwiseInPlace(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		RotateClockwiseInPlace(temp)
	}
}
