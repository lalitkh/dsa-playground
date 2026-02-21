package lib

import "strings"

// FindGCD finds the greatest common divisor of two integers using Euclidean algorithm.
// Time complexity: O(log(min(a, b)))
func FindGCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// MergeAlternately merges two strings by alternating characters.
// Optimized using strings.Builder for better performance.
// Time complexity: O(n + m) where n, m are lengths of word1, word2
func MergeAlternately(word1, word2 string) string {
	var result strings.Builder
	len1, len2 := len(word1), len(word2)
	maxLen := len1
	if len2 > maxLen {
		maxLen = len2
	}

	result.Grow(len1 + len2)

	for i := 0; i < maxLen; i++ {
		if i < len1 {
			result.WriteByte(word1[i])
		}
		if i < len2 {
			result.WriteByte(word2[i])
		}
	}

	return result.String()
}

// RearrangeArray rearranges array such that arr[i] == i, else -1.
// Optimized using a map for O(n) lookup.
// Time complexity: O(n), Space complexity: O(n)
func RearrangeArray(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	for i := range result {
		result[i] = -1
	}

	valueMap := make(map[int]bool)
	for _, val := range arr {
		if val >= 0 && val < n {
			valueMap[val] = true
		}
	}

	for i := 0; i < n; i++ {
		if valueMap[i] {
			result[i] = i
		}
	}
	return result
}

// RearrangeArrayInPlace rearranges array in-place such that arr[i] == i.
// Time complexity: O(n), Space complexity: O(1)
func RearrangeArrayInPlace(arr []int) {
	n := len(arr)
	for i := 0; i < n; i++ {
		for arr[i] != -1 && arr[i] != i {
			targetIdx := arr[i]
			if targetIdx < 0 || targetIdx >= n {
				break
			}
			arr[i], arr[targetIdx] = arr[targetIdx], arr[i]
			if arr[i] == arr[targetIdx] {
				break
			}
		}
	}
}

// RotateArrayClockwise rotates array clockwise by one position using extra space.
// Time complexity: O(n), Space complexity: O(n)
func RotateArrayClockwise(arr []int) []int {
	n := len(arr)
	if n == 0 {
		return arr
	}

	result := make([]int, n)
	result[0] = arr[n-1]
	copy(result[1:], arr[:n-1])
	return result
}

// RotateArrayClockwiseInPlace rotates array clockwise by one position in-place.
// Time complexity: O(n), Space complexity: O(1)
func RotateArrayClockwiseInPlace(arr []int) {
	n := len(arr)
	if n == 0 {
		return
	}

	last := arr[n-1]
	for i := n - 1; i > 0; i-- {
		arr[i] = arr[i-1]
	}
	arr[0] = last
}

// ReverseArray reverses array using extra space.
// Time complexity: O(n), Space complexity: O(n)
func ReverseArray(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = arr[n-1-i]
	}
	return result
}

// ReverseArrayInPlace reverses array in-place using two pointers.
// Time complexity: O(n), Space complexity: O(1)
func ReverseArrayInPlace(arr []int) {
	n := len(arr)
	for i := 0; i < n/2; i++ {
		arr[i], arr[n-1-i] = arr[n-1-i], arr[i]
	}
}
