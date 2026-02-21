package lib

import (
	"reflect"
	"testing"
)

func TestFindGCD(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"Basic case", 54, 24, 6},
		{"Coprime numbers", 17, 19, 1},
		{"Same numbers", 50, 50, 50},
		{"With zero", 0, 5, 5},
		{"Negative numbers", -12, 8, 4},
		{"Both negative", -54, -24, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindGCD(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("FindGCD(%d, %d) = %d; expected %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestMergeAlternately(t *testing.T) {
	tests := []struct {
		name     string
		word1    string
		word2    string
		expected string
	}{
		{"Equal length", "abc", "def", "adbecf"},
		{"First longer", "abcd", "ef", "aebfcd"},
		{"Second longer", "ab", "defg", "adbefg"},
		{"Empty first", "", "abc", "abc"},
		{"Empty second", "abc", "", "abc"},
		{"Both empty", "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MergeAlternately(tt.word1, tt.word2)
			if result != tt.expected {
				t.Errorf("MergeAlternately(%q, %q) = %q; expected %q",
					tt.word1, tt.word2, result, tt.expected)
			}
		})
	}
}

func TestRearrangeArray(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{-1, -1, 6, 1, 9, 3, 2, -1, 4, -1}, []int{-1, 1, 2, 3, 4, -1, 6, -1, -1, 9}},
		{"All present", []int{0, 1, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
		{"None present", []int{5, 6, 7, 8, 9}, []int{-1, -1, -1, -1, -1}},
		{"Empty array", []int{}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RearrangeArray(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("RearrangeArray(%v) = %v; expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRearrangeArrayInPlace(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{-1, -1, 6, 1, 9, 3, 2, -1, 4, -1}, []int{-1, 1, 2, 3, 4, -1, 6, -1, -1, 9}},
		{"All present", []int{0, 1, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := make([]int, len(tt.input))
			copy(arr, tt.input)
			RearrangeArrayInPlace(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("RearrangeArrayInPlace(%v) = %v; expected %v", tt.input, arr, tt.expected)
			}
		})
	}
}

func TestRotateArrayClockwise(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Basic case", []int{1, 2, 3, 4, 5}, []int{5, 1, 2, 3, 4}},
		{"Single element", []int{1}, []int{1}},
		{"Two elements", []int{1, 2}, []int{2, 1}},
		{"Empty array", []int{}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RotateArrayClockwise(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("RotateArrayClockwise(%v) = %v; expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRotateArrayClockwiseInPlace(t *testing.T) {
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
			RotateArrayClockwiseInPlace(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("RotateArrayClockwiseInPlace(%v) = %v; expected %v", tt.input, arr, tt.expected)
			}
		})
	}
}

func TestReverseArray(t *testing.T) {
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
			result := ReverseArray(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ReverseArray(%v) = %v; expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestReverseArrayInPlace(t *testing.T) {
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
			ReverseArrayInPlace(arr)
			if !reflect.DeepEqual(arr, tt.expected) {
				t.Errorf("ReverseArrayInPlace(%v) = %v; expected %v", tt.input, arr, tt.expected)
			}
		})
	}
}

func BenchmarkMergeAlternately(b *testing.B) {
	word1 := "abcdefghijklmnop"
	word2 := "qrstuvwxyz123456"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MergeAlternately(word1, word2)
	}
}

func BenchmarkRearrangeArray(b *testing.B) {
	arr := []int{-1, -1, 6, 1, 9, 3, 2, -1, 4, -1}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RearrangeArray(arr)
	}
}

func BenchmarkReverseArrayInPlace(b *testing.B) {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		temp := make([]int, len(arr))
		copy(temp, arr)
		ReverseArrayInPlace(temp)
	}
}
