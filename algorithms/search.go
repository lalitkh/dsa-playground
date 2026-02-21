package algorithms

// LinearSearch scans arr from left to right looking for key.
// Returns the 0-based index and true if found, or (-1, false) otherwise.
//
// Use this when the data is unsorted or the dataset is small.
//
// Time complexity:  O(n)
// Space complexity: O(1)
func LinearSearch(arr []int, key int) (int, bool) {
	for i, val := range arr {
		if val == key {
			return i, true // Found — return index immediately.
		}
	}
	return -1, false // Exhausted the array without finding key.
}

// BinarySearch searches a **sorted** slice for key using the divide-and-conquer
// approach. It repeatedly halves the search space by comparing key to the
// middle element.
//
// Returns the 0-based index and true if found, or (-1, false) otherwise.
//
// Important: the input slice MUST be sorted in ascending order for correct results.
//
// Note: mid is computed as low + (high-low)/2 instead of (low+high)/2 to
// prevent integer overflow when low and high are very large.
//
// Time complexity:  O(log n)
// Space complexity: O(1)
func BinarySearch(arr []int, key int) (int, bool) {
	low, high := 0, len(arr)-1

	for low <= high {
		mid := low + (high-low)/2 // Overflow-safe midpoint calculation.

		if arr[mid] == key {
			return mid, true // Found the key at mid.
		} else if arr[mid] > key {
			high = mid - 1 // Key is in the left half.
		} else {
			low = mid + 1 // Key is in the right half.
		}
	}

	return -1, false // Key not present in the array.
}

// FindMax returns the maximum value in a slice of integers.
// Returns (0, nil) for an empty slice.
//
// Time complexity:  O(n)
// Space complexity: O(1)
func FindMax(arr []int) (int, error) {
	if len(arr) == 0 {
		return 0, nil
	}

	max := arr[0] // Start with the first element as the candidate.
	for _, val := range arr[1:] {
		if val > max {
			max = val // Update candidate when a larger value is found.
		}
	}
	return max, nil
}
