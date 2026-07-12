package algo

import (
	"testing"
)

func TestFactorial(t *testing.T) {
	tests := []struct {
		input    int
		expected uint64
	}{
		{0, 1},
		{1, 1},
		{5, 120},
		{10, 3628800},
		{-1, 0},
	}

	for _, tt := range tests {
		result := Factorial(tt.input)
		if result != tt.expected {
			t.Errorf("Factorial(%d) = %d; expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestSumOfNaturalNumbers(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 1},
		{5, 15},
		{10, 55},
		{100, 5050},
	}

	for _, tt := range tests {
		result := SumOfNaturalNumbers(tt.input)
		if result != tt.expected {
			t.Errorf("SumOfNaturalNumbers(%d) = %d; expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestIsPerfectNumber(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{6, true},
		{28, true},
		{496, true},
		{12, false},
		{1, false},
		{0, false},
	}

	for _, tt := range tests {
		result := IsPerfectNumber(tt.input)
		if result != tt.expected {
			t.Errorf("IsPerfectNumber(%d) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestIsLeapYear(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{2000, true},
		{2004, true},
		{1900, false},
		{2001, false},
		{2020, true},
	}

	for _, tt := range tests {
		result := IsLeapYear(tt.input)
		if result != tt.expected {
			t.Errorf("IsLeapYear(%d) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{2, true},
		{3, true},
		{5, true},
		{7, true},
		{11, true},
		{4, false},
		{6, false},
		{9, false},
		{1, false},
		{0, false},
	}

	for _, tt := range tests {
		result := IsPrime(tt.input)
		if result != tt.expected {
			t.Errorf("IsPrime(%d) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestReverseNumber(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{123, 321},
		{1000, 1},
		{12345, 54321},
		{0, 0},
	}

	for _, tt := range tests {
		result := ReverseNumber(tt.input)
		if result != tt.expected {
			t.Errorf("ReverseNumber(%d) = %d; expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestIsArmstrong(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{153, true},
		{370, true},
		{371, true},
		{407, true},
		{123, false},
		{100, false},
	}

	for _, tt := range tests {
		result := IsArmstrong(tt.input)
		if result != tt.expected {
			t.Errorf("IsArmstrong(%d) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{121, true},
		{12321, true},
		{1, true},
		{123, false},
		{1000, false},
	}

	for _, tt := range tests {
		result := IsPalindrome(tt.input)
		if result != tt.expected {
			t.Errorf("IsPalindrome(%d) = %v; expected %v", tt.input, result, tt.expected)
		}
	}
}

func TestGCD(t *testing.T) {
	tests := []struct {
		a, b     int
		expected int
	}{
		{12, 8, 4},
		{54, 24, 6},
		{17, 19, 1},
		{100, 50, 50},
		{0, 5, 5},
	}

	for _, tt := range tests {
		result := GCD(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("GCD(%d, %d) = %d; expected %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		base, exp int
		expected  int
	}{
		{2, 0, 1},
		{2, 1, 2},
		{2, 4, 16},
		{3, 3, 27},
		{5, 2, 25},
	}

	for _, tt := range tests {
		result := Power(tt.base, tt.exp)
		if result != tt.expected {
			t.Errorf("Power(%d, %d) = %d; expected %d", tt.base, tt.exp, result, tt.expected)
		}
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{5, 5},
		{8, 21},
		{10, 55},
	}

	for _, tt := range tests {
		result := Fibonacci(tt.input)
		if result != tt.expected {
			t.Errorf("Fibonacci(%d) = %d; expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestFibonacciMemoized(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{5, 5},
		{8, 21},
		{10, 55},
	}

	for _, tt := range tests {
		result := FibonacciMemoized(tt.input)
		if result != tt.expected {
			t.Errorf("FibonacciMemoized(%d) = %d; expected %d", tt.input, result, tt.expected)
		}
	}
}

func BenchmarkFactorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Factorial(20)
	}
}

func BenchmarkFibonacci(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(20)
	}
}

func BenchmarkFibonacciMemoized(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FibonacciMemoized(20)
	}
}

func BenchmarkIsPrime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPrime(104729)
	}
}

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

func TestNewRectangle(t *testing.T) {
	tests := []struct {
		name        string
		length      float64
		breadth     float64
		shouldError bool
	}{
		{"Valid rectangle", 5.0, 3.0, false},
		{"Zero length", 0, 3.0, true},
		{"Zero breadth", 5.0, 0, true},
		{"Negative length", -5.0, 3.0, true},
		{"Negative breadth", 5.0, -3.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rect, err := NewRectangle(tt.length, tt.breadth)
			if tt.shouldError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if rect == nil {
					t.Error("Expected rectangle, got nil")
				}
			}
		})
	}
}

func TestRectangleArea(t *testing.T) {
	rect, _ := NewRectangle(5.0, 3.0)
	expected := 15.0
	result := rect.Area()
	if result != expected {
		t.Errorf("Area() = %f; expected %f", result, expected)
	}
}

func TestRectanglePerimeter(t *testing.T) {
	rect, _ := NewRectangle(5.0, 3.0)
	expected := 16.0
	result := rect.Perimeter()
	if result != expected {
		t.Errorf("Perimeter() = %f; expected %f", result, expected)
	}
}

func TestSetLength(t *testing.T) {
	rect, _ := NewRectangle(5.0, 3.0)

	err := rect.SetLength(10.0)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if rect.Length != 10.0 {
		t.Errorf("Length = %f; expected 10.0", rect.Length)
	}

	err = rect.SetLength(-5.0)
	if err == nil {
		t.Error("Expected error for negative length, got nil")
	}
}

func TestSetBreadth(t *testing.T) {
	rect, _ := NewRectangle(5.0, 3.0)

	err := rect.SetBreadth(7.0)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if rect.Breadth != 7.0 {
		t.Errorf("Breadth = %f; expected 7.0", rect.Breadth)
	}

	err = rect.SetBreadth(0)
	if err == nil {
		t.Error("Expected error for zero breadth, got nil")
	}
}
