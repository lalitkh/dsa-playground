// Package arrays provides common array/slice manipulation operations including
// rearrangement, rotation, reversal, merging, and sliding-window computations.
package arrays

// RearrangeArray produces a new slice where result[i] == i if i exists in arr,
// otherwise result[i] == -1. The original slice is not modified.
//
// Example: [-1, -1, 6, 1, 9, 3, 2, -1, 4, -1] → [-1, 1, 2, 3, 4, -1, 6, -1, -1, 9]
//
// Time complexity:  O(n)
// Space complexity: O(n) for the result slice
func RearrangeArray(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	for i := range result {
		result[i] = -1 // Initialize every position to -1 (absent).
	}

	// Place each valid value at its corresponding index.
	for i := 0; i < n; i++ {
		if arr[i] >= 0 && arr[i] < n {
			result[arr[i]] = arr[i]
		}
	}
	return result
}

// RearrangeArrayInPlace rearranges arr so that arr[i] == i wherever possible,
// setting positions to -1 when no matching value exists. Operates in-place.
//
// Algorithm: for each index i, repeatedly swap arr[i] to its target position
// until arr[i] is either already correct, -1, or out of bounds.
//
// Time complexity:  O(n) — each element is swapped at most once
// Space complexity: O(1)
func RearrangeArrayInPlace(arr []int) {
	n := len(arr)
	for i := 0; i < n; i++ {
		for arr[i] != -1 && arr[i] != i {
			targetIdx := arr[i]
			if targetIdx < 0 || targetIdx >= n {
				break // Value is out of valid range — leave as-is.
			}
			arr[i], arr[targetIdx] = arr[targetIdx], arr[i] // Swap element to its home index.
			if arr[i] == arr[targetIdx] {
				break // Avoid infinite loop on duplicate values.
			}
		}
	}
}

// RotateClockwise rotates a slice one position to the right, returning a new slice.
// The last element wraps around to become the first.
//
// Example: [1, 2, 3, 4, 5] → [5, 1, 2, 3, 4]
//
// Time complexity:  O(n)
// Space complexity: O(n) for the result slice
func RotateClockwise(arr []int) []int {
	n := len(arr)
	if n == 0 {
		return arr
	}

	result := make([]int, n)
	result[0] = arr[n-1]        // Last element wraps to the front.
	copy(result[1:], arr[:n-1]) // Shift all other elements one position right.
	return result
}

// RotateClockwiseInPlace rotates a slice one position to the right in-place.
// Saves the last element, shifts everything right by one, then places the
// saved element at index 0.
//
// Time complexity:  O(n)
// Space complexity: O(1)
func RotateClockwiseInPlace(arr []int) {
	n := len(arr)
	if n == 0 {
		return
	}

	last := arr[n-1] // Save the last element before it gets overwritten.
	for i := n - 1; i > 0; i-- {
		arr[i] = arr[i-1] // Shift each element one position to the right.
	}
	arr[0] = last // Place the saved last element at the front.
}

// Reverse returns a new slice with elements in reverse order.
// The original slice is not modified.
//
// Example: [1, 2, 3, 4, 5] → [5, 4, 3, 2, 1]
//
// Time complexity:  O(n)
// Space complexity: O(n) for the result slice
func Reverse(arr []int) []int {
	n := len(arr)
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = arr[n-1-i] // Map element from the back to the front.
	}
	return result
}

// ReverseInPlace reverses a slice using the two-pointer technique.
// Pointers start at both ends and swap inward until they meet.
//
// Time complexity:  O(n)
// Space complexity: O(1)
func ReverseInPlace(arr []int) {
	n := len(arr)
	for i := 0; i < n/2; i++ {
		arr[i], arr[n-1-i] = arr[n-1-i], arr[i] // Swap mirror positions.
	}
}

// MergeSortedArrays merges sorted slice b (length n) into sorted slice a
// (which has m real elements followed by n zero-value placeholders).
// After the call, a contains all m+n elements in sorted order.
//
// Algorithm: three pointers start at the ends of a's real portion, b, and
// a's total capacity, filling a from right to left with the larger element.
// This avoids overwriting elements that haven't been read yet.
//
// Example: a=[1,3,5,0,0,0] m=3, b=[2,4,6] n=3 → a=[1,2,3,4,5,6]
//
// Time complexity:  O(m + n)
// Space complexity: O(1)
func MergeSortedArrays(a []int, m int, b []int, n int) {
	i, j, k := m-1, n-1, m+n-1 // i scans a, j scans b, k is the write position.

	// Compare from the back and place the larger element at position k.
	for i >= 0 && j >= 0 {
		if a[i] > b[j] {
			a[k] = a[i]
			i--
		} else {
			a[k] = b[j]
			j--
		}
		k--
	}

	// If b has remaining elements, copy them (a's are already in place).
	for j >= 0 {
		a[k] = b[j]
		j--
		k--
	}
}

// FindMaxAverage finds the maximum average of any contiguous subarray of
// length k using the sliding window technique.
//
// Algorithm:
//  1. Compute the sum of the first window (indices 0..k-1).
//  2. Slide the window one position at a time: subtract the element leaving
//     the window and add the element entering it.
//  3. Track the maximum window sum seen so far.
//  4. Return maxSum / k.
//
// Example: arr=[1,12,-5,-6,50,3] k=4 → max window is [12,-5,-6,50]=51 → 12.75
//
// Time complexity:  O(n)
// Space complexity: O(1)
func FindMaxAverage(arr []int, k int) float64 {
	n := len(arr)
	if n < k || k <= 0 {
		return 0
	}

	// Step 1: sum the first window.
	sum := 0
	for i := 0; i < k; i++ {
		sum += arr[i]
	}

	// Step 2–3: slide the window and track the maximum sum.
	maxSum := sum
	for i := k; i < n; i++ {
		sum = sum - arr[i-k] + arr[i] // Remove leftmost, add rightmost.
		if sum > maxSum {
			maxSum = sum
		}
	}

	return float64(maxSum) / float64(k) // Step 4: convert to average.
}
