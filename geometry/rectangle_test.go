package geometry

import "testing"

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
