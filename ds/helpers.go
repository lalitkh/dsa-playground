package ds

// FindGCD finds the greatest common divisor of two integers using the
// Euclidean algorithm. Handles negative inputs by taking absolute values.
//
// Example: FindGCD(54, 24) → GCD(24, 6) → GCD(6, 0) → 6
//
// Time complexity:  O(log min(a, b))
// Space complexity: O(1)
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
