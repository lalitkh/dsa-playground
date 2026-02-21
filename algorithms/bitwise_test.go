package algorithms

import "testing"

func TestCalculateMaximum(t *testing.T) {
	tests := []struct {
		name        string
		n, k        int
		expectedAnd int
		expectedOr  int
		expectedXor int
	}{
		{"n=5, k=4", 5, 4, 2, 3, 3},
		{"n=8, k=5", 8, 5, 4, 3, 4},
		{"n=3, k=3", 3, 3, 2, 0, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateMaximum(tt.n, tt.k)
			if result.MaxAnd != tt.expectedAnd {
				t.Errorf("MaxAnd: expected %d, got %d", tt.expectedAnd, result.MaxAnd)
			}
			if result.MaxOr != tt.expectedOr {
				t.Errorf("MaxOr: expected %d, got %d", tt.expectedOr, result.MaxOr)
			}
			if result.MaxXor != tt.expectedXor {
				t.Errorf("MaxXor: expected %d, got %d", tt.expectedXor, result.MaxXor)
			}
		})
	}
}

func BenchmarkCalculateMaximum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CalculateMaximum(100, 50)
	}
}
