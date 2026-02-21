package geometry

// Complex represents a complex number of the form (Real + Img·i),
// where i is the imaginary unit (i² = -1).
//
// Example: Complex{Real: 3, Img: 4} represents 3 + 4i.
type Complex struct {
	Real int // Real is the real part of the complex number.
	Img  int // Img is the imaginary part of the complex number.
}

// NewComplex is a convenience constructor for creating a Complex value.
func NewComplex(real, img int) Complex {
	return Complex{Real: real, Img: img}
}

// Add returns the sum of two complex numbers.
//
// Formula: (a + bi) + (c + di) = (a+c) + (b+d)i
//
// Time complexity: O(1)
func (c Complex) Add(other Complex) Complex {
	return Complex{
		Real: c.Real + other.Real, // Sum of real parts.
		Img:  c.Img + other.Img,   // Sum of imaginary parts.
	}
}

// Subtract returns the difference of two complex numbers.
//
// Formula: (a + bi) - (c + di) = (a-c) + (b-d)i
//
// Time complexity: O(1)
func (c Complex) Subtract(other Complex) Complex {
	return Complex{
		Real: c.Real - other.Real, // Difference of real parts.
		Img:  c.Img - other.Img,   // Difference of imaginary parts.
	}
}

// Multiply returns the product of two complex numbers using the FOIL method.
//
// Formula: (a + bi) × (c + di) = (ac - bd) + (ad + bc)i
//
// Derivation:
//
//	(a + bi)(c + di) = ac + adi + bci + bdi²
//	                 = ac + (ad + bc)i + bd(-1)    [since i² = -1]
//	                 = (ac - bd) + (ad + bc)i
//
// Time complexity: O(1)
func (c Complex) Multiply(other Complex) Complex {
	return Complex{
		Real: c.Real*other.Real - c.Img*other.Img, // ac - bd
		Img:  c.Real*other.Img + c.Img*other.Real, // ad + bc
	}
}
