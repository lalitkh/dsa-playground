package algorithms

import "testing"

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		name          string
		arr           []int
		key           int
		expectedIndex int
		expectedFound bool
	}{
		{"Found at beginning", []int{1, 2, 3, 4, 5}, 1, 0, true},
		{"Found at end", []int{1, 2, 3, 4, 5}, 5, 4, true},
		{"Found in middle", []int{1, 2, 3, 4, 5}, 3, 2, true},
		{"Not found", []int{1, 2, 3, 4, 5}, 10, -1, false},
		{"Empty array", []int{}, 5, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index, found := LinearSearch(tt.arr, tt.key)
			if index != tt.expectedIndex {
				t.Errorf("Expected index %d, got %d", tt.expectedIndex, index)
			}
			if found != tt.expectedFound {
				t.Errorf("Expected found %v, got %v", tt.expectedFound, found)
			}
		})
	}
}

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name          string
		arr           []int
		key           int
		expectedIndex int
		expectedFound bool
	}{
		{"Found at beginning", []int{1, 2, 3, 4, 5}, 1, 0, true},
		{"Found at end", []int{1, 2, 3, 4, 5}, 5, 4, true},
		{"Found in middle", []int{1, 2, 3, 4, 5}, 3, 2, true},
		{"Not found", []int{1, 2, 3, 4, 5}, 10, -1, false},
		{"Empty array", []int{}, 5, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index, found := BinarySearch(tt.arr, tt.key)
			if index != tt.expectedIndex {
				t.Errorf("Expected index %d, got %d", tt.expectedIndex, index)
			}
			if found != tt.expectedFound {
				t.Errorf("Expected found %v, got %v", tt.expectedFound, found)
			}
		})
	}
}

func TestFindMax(t *testing.T) {
	tests := []struct {
		name     string
		arr      []int
		expected int
	}{
		{"Positive numbers", []int{1, 5, 3, 9, 2}, 9},
		{"Negative numbers", []int{-5, -1, -10, -3}, -1},
		{"Mixed numbers", []int{-5, 10, -3, 20, 0}, 20},
		{"Single element", []int{42}, 42},
		{"Empty array", []int{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max, _ := FindMax(tt.arr)
			if max != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, max)
			}
		})
	}
}

func BenchmarkLinearSearch(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LinearSearch(arr, 7)
	}
}

func BenchmarkBinarySearch(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		BinarySearch(arr, 7)
	}
}
