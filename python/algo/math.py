"""Mathematical and geometric utility functions in Python."""

import math

def factorial(n: int) -> int:
    """Computes n! (n factorial) iteratively."""
    if n < 0:
        return 0
    if n == 0 or n == 1:
        return 1

    result = 1
    for i in range(2, n + 1):
        result *= i
    return result


def sum_of_natural_numbers(n: int) -> int:
    """Returns the sum 1 + 2 + ... + n using the Gauss formula."""
    return n * (n + 1) // 2


def is_perfect_number(n: int) -> bool:
    """Checks whether n equals the sum of its proper divisors."""
    if n <= 1:
        return False

    s = 1
    i = 2
    while i * i <= n:
        if n % i == 0:
            s += i
            if i != n // i:
                s += n // i
        i += 1
    return s == n


def is_leap_year(year: int) -> bool:
    """Determines whether a given year is a leap year."""
    if year % 400 == 0:
        return True
    if year % 100 == 0:
        return False
    return year % 4 == 0


def is_prime(n: int) -> bool:
    """Checks whether n is a prime number."""
    if n <= 1:
        return False
    if n <= 3:
        return True
    if n % 2 == 0 or n % 3 == 0:
        return False

    i = 5
    while i * i <= n:
        if n % i == 0 or n % (i + 2) == 0:
            return False
        i += 6
    return True


def find_factors(n: int) -> list[int]:
    """Returns all proper divisors of n."""
    if n <= 0:
        return []

    factors = []
    i = 1
    while i * i <= n:
        if n % i == 0:
            factors.append(i)
            if i != n // i and i != 1:
                factors.append(n // i)
        i += 1
    return factors


def reverse_number(n: int) -> int:
    """Reverses the digits of a non-negative integer."""
    rev = 0
    while n > 0:
        rev = rev * 10 + n % 10
        n //= 10
    return rev


def is_armstrong(n: int) -> bool:
    """Checks whether n is an Armstrong number (3 digits)."""
    if n < 0:
        return False

    temp = n
    total = 0
    while temp > 0:
        digit = temp % 10
        total += digit ** 3
        temp //= 10
    return total == n


def is_palindrome(n: int) -> bool:
    """Checks whether a non-negative integer is a palindrome."""
    return n == reverse_number(n)


def gcd(a: int, b: int) -> int:
    """Computes the Greatest Common Divisor using the Euclidean algorithm."""
    a, b = abs(a), abs(b)
    while b != 0:
        a, b = b, a % b
    return a


def power(base: int, exp: int) -> int:
    """Computes base^exp using binary exponentiation."""
    if exp == 0:
        return 1
    if exp < 0:
        return 0

    result = 1
    while exp > 0:
        if exp % 2 == 1:
            result *= base
        base *= base
        exp //= 2
    return result


def fibonacci(n: int) -> int:
    """Returns the n-th Fibonacci number."""
    if n <= 0:
        return 0
    if n == 1:
        return 1

    a, b = 0, 1
    for _ in range(2, n + 1):
        a, b = b, a + b
    return b


def fibonacci_series(n: int) -> list[int]:
    """Returns the first n Fibonacci numbers as a list."""
    if n <= 0:
        return []

    series = [0] * n
    if n >= 1:
        series[0] = 0
    if n >= 2:
        series[1] = 1

    for i in range(2, n):
        series[i] = series[i - 1] + series[i - 2]
    return series


def fibonacci_memoized(n: int) -> int:
    """Returns the n-th Fibonacci number using memoized recursion."""
    memo = {}
    def fib_memo(x: int) -> int:
        if x <= 1:
            return x
        if x in memo:
            return memo[x]
        memo[x] = fib_memo(x - 1) + fib_memo(x - 2)
        return memo[x]
    return fib_memo(n)


class Complex:
    """Complex number representation (Real + Img * i)."""
    def __init__(self, real: int, img: int):
        self.Real = real
        self.Img = img

    def add(self, other: 'Complex') -> 'Complex':
        return Complex(self.Real + other.Real, self.Img + other.Img)

    def subtract(self, other: 'Complex') -> 'Complex':
        return Complex(self.Real - other.Real, self.Img - other.Img)

    def multiply(self, other: 'Complex') -> 'Complex':
        real = self.Real * other.Real - self.Img * other.Img
        img = self.Real * other.Img + self.Img * other.Real
        return Complex(real, img)

    Add = add
    Subtract = subtract
    Multiply = multiply


class Rectangle:
    """Rectangle with validated positive dimensions."""
    def __init__(self, length: float, breadth: float):
        if length <= 0 or breadth <= 0:
            raise ValueError("length and breadth must be greater than zero")
        self.Length = length
        self.Breadth = breadth

    def area(self) -> float:
        return self.Length * self.Breadth

    def perimeter(self) -> float:
        return 2 * (self.Length + self.Breadth)

    def set_length(self, length: float) -> None:
        if length <= 0:
            raise ValueError("length must be greater than zero")
        self.Length = length

    def set_breadth(self, breadth: float) -> None:
        if breadth <= 0:
            raise ValueError("breadth must be greater than zero")
        self.Breadth = breadth

    Area = area
    Perimeter = perimeter
    SetLength = set_length
    SetBreadth = set_breadth


# Go compatibility aliases
Factorial = factorial
SumOfNaturalNumbers = sum_of_natural_numbers
IsPerfectNumber = is_perfect_number
IsLeapYear = is_leap_year
IsPrime = is_prime
FindFactors = find_factors
ReverseNumber = reverse_number
IsArmstrong = is_armstrong
IsPalindrome = is_palindrome
GCD = gcd
Power = power
Fibonacci = fibonacci
FibonacciSeries = fibonacci_series
FibonacciMemoized = fibonacci_memoized
NewComplex = lambda r, i: Complex(r, i)
NewRectangle = lambda l, b: Rectangle(l, b)
