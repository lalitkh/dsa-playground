package ds

import "testing"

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
