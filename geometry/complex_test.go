package geometry

import "testing"

func TestComplexAdd(t *testing.T) {
	tests := []struct {
		name     string
		c1       Complex
		c2       Complex
		expected Complex
	}{
		{"Positive numbers", Complex{3, 4}, Complex{1, 2}, Complex{4, 6}},
		{"With negatives", Complex{5, -3}, Complex{-2, 7}, Complex{3, 4}},
		{"Zero", Complex{0, 0}, Complex{5, 3}, Complex{5, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.c1.Add(tt.c2)
			if result != tt.expected {
				t.Errorf("Add() = %v; expected %v", result, tt.expected)
			}
		})
	}
}

func TestComplexSubtract(t *testing.T) {
	tests := []struct {
		name     string
		c1       Complex
		c2       Complex
		expected Complex
	}{
		{"Positive numbers", Complex{5, 7}, Complex{2, 3}, Complex{3, 4}},
		{"With negatives", Complex{3, 4}, Complex{5, 2}, Complex{-2, 2}},
		{"Zero", Complex{5, 3}, Complex{0, 0}, Complex{5, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.c1.Subtract(tt.c2)
			if result != tt.expected {
				t.Errorf("Subtract() = %v; expected %v", result, tt.expected)
			}
		})
	}
}

func TestComplexMultiply(t *testing.T) {
	tests := []struct {
		name     string
		c1       Complex
		c2       Complex
		expected Complex
	}{
		{"Basic multiplication", Complex{2, 3}, Complex{4, 5}, Complex{-7, 22}},
		{"With zero", Complex{5, 3}, Complex{0, 0}, Complex{0, 0}},
		{"Identity-like", Complex{1, 0}, Complex{5, 3}, Complex{5, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.c1.Multiply(tt.c2)
			if result != tt.expected {
				t.Errorf("Multiply() = %v; expected %v", result, tt.expected)
			}
		})
	}
}
