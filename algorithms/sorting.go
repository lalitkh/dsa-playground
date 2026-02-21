// Package algorithms provides common algorithm implementations including
// sorting (bubble, insertion, selection), searching (linear, binary),
// and bitwise operations.
package algorithms

// BubbleSort sorts a slice of integers in ascending order using the
// bubble sort algorithm. It repeatedly steps through the list, compares
// adjacent elements, and swaps them if they are in the wrong order.
//
// Optimization: an early-exit flag ("swapped") stops iteration when no
// swaps occur in a full pass, meaning the array is already sorted.
//
// Time complexity:  O(n²) worst/average, O(n) best (already sorted)
// Space complexity: O(1) — sorts in place
// Stability:        Stable (equal elements retain their relative order)
func BubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		swapped := false // Track whether any swap happened in this pass.
		for j := 0; j < n-1-i; j++ {
			if arr[j+1] < arr[j] {
				arr[j], arr[j+1] = arr[j+1], arr[j] // Swap adjacent out-of-order pair.
				swapped = true
			}
		}
		if !swapped {
			break // Array is sorted — no swaps means all elements are in order.
		}
	}
}

// InsertionSort sorts a slice of integers in ascending order using the
// insertion sort algorithm. It builds the sorted portion one element at
// a time by inserting each new element into its correct position among
// the already-sorted elements to its left.
//
// Best suited for small or nearly-sorted datasets.
//
// Time complexity:  O(n²) worst/average, O(n) best (already sorted)
// Space complexity: O(1) — sorts in place
// Stability:        Stable
func InsertionSort(arr []int) {
	n := len(arr)
	for i := 1; i < n; i++ {
		key := arr[i] // The element to be inserted into the sorted portion.
		j := i - 1

		// Shift elements that are greater than key one position to the right.
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key // Place key in its correct sorted position.
	}
}

// SelectionSort sorts a slice of integers in ascending order using the
// selection sort algorithm. On each iteration it finds the minimum element
// from the unsorted portion and swaps it into the next position of the
// sorted portion.
//
// Time complexity:  O(n²) for all cases (always scans the unsorted portion)
// Space complexity: O(1) — sorts in place
// Stability:        Not stable (swaps can change relative order of equal elements)
func SelectionSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		minIdx := i // Assume current position holds the minimum.
		for j := i + 1; j < n; j++ {
			if arr[j] < arr[minIdx] {
				minIdx = j // Found a smaller element — update minimum index.
			}
		}
		arr[i], arr[minIdx] = arr[minIdx], arr[i] // Swap minimum into sorted position.
	}
}
