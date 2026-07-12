// Mathematical utility functions including number theory (primes, GCD, factors),
// number properties (palindrome, Armstrong, perfect), combinatorics (factorial),
// and sequence generation (Fibonacci).

package algo

import "errors"

// Factorial computes n! (n factorial) iteratively.
// Returns 0 for negative input. Uses uint64 to support large results up to 20!.
//
// Definition: n! = 1 × 2 × 3 × … × n   (0! = 1 by convention)
//
// Time complexity: O(n)
func Factorial(n int) uint64 {
	if n < 0 {
		return 0 // Factorial is undefined for negative numbers.
	}
	if n == 0 || n == 1 {
		return 1 // Base cases: 0! = 1! = 1.
	}

	result := uint64(1)
	for i := 2; i <= n; i++ {
		result *= uint64(i) // Multiply running product by each successive integer.
	}
	return result
}

// SumOfNaturalNumbers returns the sum 1 + 2 + … + n using the Gauss formula.
// This is O(1) — far more efficient than looping.
//
// Formula: S = n × (n + 1) / 2
func SumOfNaturalNumbers(n int) int {
	return n * (n + 1) / 2
}

// IsPerfectNumber checks whether n equals the sum of its proper divisors
// (all divisors excluding n itself). Examples: 6 (1+2+3), 28 (1+2+4+7+14).
//
// Optimization: iterates only up to √n, adding both i and n/i when i divides n.
//
// Time complexity: O(√n)
func IsPerfectNumber(n int) bool {
	if n <= 1 {
		return false
	}

	sum := 1 // 1 is always a proper divisor of n > 1.
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			sum += i // i is a divisor.
			if i != n/i {
				sum += n / i // n/i is the complementary divisor (avoid counting √n twice).
			}
		}
	}
	return sum == n
}

// IsLeapYear determines whether a given year is a leap year according to
// the Gregorian calendar rules:
//  1. Divisible by 400 → leap year
//  2. Divisible by 100 → NOT a leap year
//  3. Divisible by 4   → leap year
//  4. Otherwise         → NOT a leap year
//
// Time complexity: O(1)
func IsLeapYear(year int) bool {
	if year%400 == 0 {
		return true // Rule 1: century years divisible by 400 are leap years.
	}
	if year%100 == 0 {
		return false // Rule 2: other century years are NOT leap years.
	}
	return year%4 == 0 // Rule 3: non-century years divisible by 4 are leap years.
}

// IsPrime checks whether n is a prime number (divisible only by 1 and itself).
//
// Optimization (6k±1 method): after eliminating 2 and 3, all primes are of the
// form 6k±1. So we only test divisors of that form, reducing iterations by ~3×.
//
// Time complexity: O(√n)
func IsPrime(n int) bool {
	if n <= 1 {
		return false // 0 and 1 are not prime.
	}
	if n <= 3 {
		return true // 2 and 3 are prime.
	}
	if n%2 == 0 || n%3 == 0 {
		return false // Eliminate multiples of 2 and 3 early.
	}

	// Check divisors of the form 6k-1 and 6k+1 up to √n.
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// FindFactors returns all proper divisors of n (excluding n itself).
// Returns an empty slice for n ≤ 0.
//
// Optimization: iterates only up to √n, collecting both small and large divisors.
//
// Time complexity: O(√n)
func FindFactors(n int) []int {
	if n <= 0 {
		return []int{}
	}

	factors := []int{}
	for i := 1; i*i <= n; i++ {
		if n%i == 0 {
			factors = append(factors, i) // Small divisor.
			if i != n/i && i != 1 {
				factors = append(factors, n/i) // Complementary large divisor.
			}
		}
	}
	return factors
}

// ReverseNumber reverses the digits of a non-negative integer.
// Example: 12345 → 54321, 1000 → 1.
//
// Algorithm: repeatedly extract the last digit (n%10) and append it to rev.
//
// Time complexity: O(d) where d is the number of digits
func ReverseNumber(n int) int {
	rev := 0
	for n > 0 {
		rev = rev*10 + n%10 // Shift rev left by one digit and add the last digit of n.
		n /= 10             // Remove the last digit from n.
	}
	return rev
}

// IsArmstrong checks whether n is an Armstrong (narcissistic) number.
// A 3-digit Armstrong number equals the sum of the cubes of its digits.
// Example: 153 = 1³ + 5³ + 3³ = 1 + 125 + 27 = 153.
//
// Note: this implementation checks specifically for 3-digit Armstrong numbers.
//
// Time complexity: O(d) where d is the number of digits
func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}

	temp := n
	sum := 0

	for temp > 0 {
		digit := temp % 10           // Extract the last digit.
		sum += digit * digit * digit // Add its cube to the running sum.
		temp /= 10                   // Remove the last digit.
	}

	return sum == n // Armstrong if the sum of cubed digits equals the original number.
}

// IsPalindrome checks whether a non-negative integer reads the same forwards
// and backwards. Example: 121 → true, 123 → false.
//
// Delegates to ReverseNumber and compares.
//
// Time complexity: O(d) where d is the number of digits
func IsPalindrome(n int) bool {
	return n == ReverseNumber(n)
}

// GCD computes the Greatest Common Divisor of two integers using the
// Euclidean algorithm. Handles negative inputs by taking absolute values.
//
// Algorithm: repeatedly replace (a, b) with (b, a%b) until b becomes 0.
//
// Example: GCD(54, 24) → GCD(24, 6) → GCD(6, 0) → 6
//
// Time complexity: O(log(min(a, b)))
func GCD(a, b int) int {
	if a < 0 {
		a = -a // Work with absolute values.
	}
	if b < 0 {
		b = -b
	}

	for b != 0 {
		a, b = b, a%b // Euclidean step: replace a with b, b with remainder.
	}
	return a
}

// Power computes base^exp using the fast exponentiation by squaring method.
// Returns 0 for negative exponents (integer division would yield 0).
//
// Algorithm (binary exponentiation):
//   - If exp is odd:  result *= base, then square base and halve exp.
//   - If exp is even: just square base and halve exp.
//
// Example: 2^10 → only 4 multiplications instead of 10.
//
// Time complexity: O(log exp)
func Power(base, exp int) int {
	if exp == 0 {
		return 1 // Any number to the power of 0 is 1.
	}
	if exp < 0 {
		return 0 // Integer power with negative exponent rounds to 0.
	}

	result := 1
	for exp > 0 {
		if exp%2 == 1 {
			result *= base // Odd exponent: multiply result by current base.
		}
		base *= base // Square the base for the next iteration.
		exp /= 2     // Halve the exponent.
	}
	return result
}

// Fibonacci returns the n-th Fibonacci number using an iterative approach.
// F(0)=0, F(1)=1, F(n)=F(n-1)+F(n-2).
//
// This is far more efficient than naive recursion (O(2^n)) because it
// avoids redundant sub-problem computation.
//
// Time complexity:  O(n)
// Space complexity: O(1) — only two variables track the running state
func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}

	a, b := 0, 1 // a = F(i-2), b = F(i-1)
	for i := 2; i <= n; i++ {
		a, b = b, a+b // Advance: F(i) = F(i-1) + F(i-2)
	}
	return b
}

// FibonacciSeries returns the first n Fibonacci numbers as a slice.
// Example: FibonacciSeries(6) → [0, 1, 1, 2, 3, 5]
//
// Time complexity:  O(n)
// Space complexity: O(n) for the result slice
func FibonacciSeries(n int) []int {
	if n <= 0 {
		return []int{}
	}

	series := make([]int, n) // Pre-allocate the full result slice.
	if n >= 1 {
		series[0] = 0 // F(0)
	}
	if n >= 2 {
		series[1] = 1 // F(1)
	}

	for i := 2; i < n; i++ {
		series[i] = series[i-1] + series[i-2] // F(i) = F(i-1) + F(i-2)
	}
	return series
}

// FibonacciMemoized returns the n-th Fibonacci number using top-down
// recursion with memoization. Each sub-problem is computed at most once
// and cached in a map for O(1) lookup on subsequent calls.
//
// This demonstrates the memoization technique — a key dynamic programming pattern.
//
// Time complexity:  O(n)
// Space complexity: O(n) for the memo map and call stack
func FibonacciMemoized(n int) int {
	memo := make(map[int]int) // Cache: maps n → F(n).
	return fibMemo(n, memo)
}

// fibMemo is the internal recursive helper for FibonacciMemoized.
// It checks the memo cache before computing, avoiding redundant work.
func fibMemo(n int, memo map[int]int) int {
	if n <= 1 {
		return n // Base cases: F(0)=0, F(1)=1.
	}
	if val, exists := memo[n]; exists {
		return val // Cache hit — return previously computed value.
	}
	memo[n] = fibMemo(n-1, memo) + fibMemo(n-2, memo) // Compute and cache.
	return memo[n]
}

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
