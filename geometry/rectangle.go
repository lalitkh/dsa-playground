// Package geometry provides geometric types and complex number arithmetic.
package geometry

import "errors"

// Rectangle represents a rectangle with validated positive dimensions.
// Use NewRectangle to create instances — it enforces the invariant that
// both Length and Breadth are strictly positive.
type Rectangle struct {
	Length  float64 // Length is the horizontal dimension (must be > 0).
	Breadth float64 // Breadth is the vertical dimension (must be > 0).
}

// NewRectangle creates a Rectangle after validating that both dimensions
// are strictly positive. Returns an error if either value is ≤ 0.
//
// This constructor pattern is idiomatic Go for enforcing invariants that
// a bare struct literal cannot guarantee.
func NewRectangle(length, breadth float64) (*Rectangle, error) {
	if length <= 0 || breadth <= 0 {
		return nil, errors.New("length and breadth must be greater than zero")
	}
	return &Rectangle{Length: length, Breadth: breadth}, nil
}

// Area returns the area of the rectangle (Length × Breadth).
//
// Formula: A = l × b
func (r *Rectangle) Area() float64 {
	return r.Length * r.Breadth
}

// Perimeter returns the perimeter of the rectangle.
//
// Formula: P = 2 × (l + b)
func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Length + r.Breadth)
}

// SetLength updates the rectangle's length after validating it is positive.
// Returns an error without modifying the rectangle if length ≤ 0.
func (r *Rectangle) SetLength(length float64) error {
	if length <= 0 {
		return errors.New("length must be greater than zero")
	}
	r.Length = length
	return nil
}

// SetBreadth updates the rectangle's breadth after validating it is positive.
// Returns an error without modifying the rectangle if breadth ≤ 0.
func (r *Rectangle) SetBreadth(breadth float64) error {
	if breadth <= 0 {
		return errors.New("breadth must be greater than zero")
	}
	r.Breadth = breadth
	return nil
}
