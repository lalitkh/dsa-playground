package algorithms

// BitwiseResult holds the maximum values found for each bitwise operation
// (AND, OR, XOR) across all pairs (i, j) where 1 ≤ i < j ≤ n and
// the result is strictly less than k.
type BitwiseResult struct {
	MaxAnd int // MaxAnd is the largest (i & j) < k found.
	MaxOr  int // MaxOr  is the largest (i | j) < k found.
	MaxXor int // MaxXor is the largest (i ^ j) < k found.
}

// CalculateMaximum evaluates every unique pair (i, j) with 1 ≤ i < j ≤ n
// and returns the maximum AND, OR, and XOR values that are strictly less than k.
//
// Bitwise refresher:
//   - AND (&):  bits set in BOTH operands          (e.g. 5 & 3 = 101 & 011 = 001 = 1)
//   - OR  (|):  bits set in EITHER operand          (e.g. 5 | 3 = 101 | 011 = 111 = 7)
//   - XOR (^):  bits set in exactly ONE operand     (e.g. 5 ^ 3 = 101 ^ 011 = 110 = 6)
//
// Time complexity:  O(n²) — iterates over all n*(n-1)/2 pairs
// Space complexity: O(1)
func CalculateMaximum(n, k int) BitwiseResult {
	result := BitwiseResult{}

	// Enumerate every unique pair (i, j) where i < j.
	for i := 1; i <= n; i++ {
		for j := i + 1; j <= n; j++ {
			andResult := i & j // Bitwise AND of the pair.
			orResult := i | j  // Bitwise OR of the pair.
			xorResult := i ^ j // Bitwise XOR of the pair.

			// Update maximums only when the result is strictly less than k.
			if andResult < k && andResult > result.MaxAnd {
				result.MaxAnd = andResult
			}
			if orResult < k && orResult > result.MaxOr {
				result.MaxOr = orResult
			}
			if xorResult < k && xorResult > result.MaxXor {
				result.MaxXor = xorResult
			}
		}
	}

	return result
}
