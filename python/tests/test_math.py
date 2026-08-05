"""Tests for math functions."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from algo import (
    factorial,
    sum_of_natural_numbers,
    is_perfect_number,
    is_leap_year,
    is_prime,
    reverse_number,
    is_armstrong,
    is_palindrome,
    gcd,
    power,
    fibonacci,
    fibonacci_memoized,
    Complex,
    Rectangle,
)


class TestFactorial(unittest.TestCase):
    def test_factorial(self):
        cases = [(0, 1), (1, 1), (5, 120), (10, 3628800), (-1, 0)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(factorial(input), expected)


class TestSumOfNaturalNumbers(unittest.TestCase):
    def test_sum(self):
        cases = [(0, 0), (1, 1), (5, 15), (10, 55), (100, 5050)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(sum_of_natural_numbers(input), expected)


class TestIsPerfectNumber(unittest.TestCase):
    def test_is_perfect(self):
        cases = [(6, True), (28, True), (496, True), (12, False), (1, False), (0, False)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_perfect_number(input), expected)


class TestIsLeapYear(unittest.TestCase):
    def test_leap(self):
        cases = [(2000, True), (2004, True), (1900, False), (2001, False), (2020, True)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_leap_year(input), expected)


class TestIsPrime(unittest.TestCase):
    def test_prime(self):
        cases = [
            (2, True), (3, True), (5, True), (7, True), (11, True),
            (4, False), (6, False), (9, False), (1, False), (0, False),
        ]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_prime(input), expected)


class TestReverseNumber(unittest.TestCase):
    def test_reverse(self):
        cases = [(123, 321), (1000, 1), (12345, 54321), (0, 0)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(reverse_number(input), expected)


class TestIsArmstrong(unittest.TestCase):
    def test_armstrong(self):
        cases = [(153, True), (370, True), (371, True), (407, True), (123, False), (100, False)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_armstrong(input), expected)


class TestIsPalindrome(unittest.TestCase):
    def test_palindrome(self):
        cases = [(121, True), (12321, True), (1, True), (123, False), (1000, False)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(is_palindrome(input), expected)


class TestGCD(unittest.TestCase):
    def test_gcd(self):
        cases = [(12, 8, 4), (54, 24, 6), (17, 19, 1), (100, 50, 50), (0, 5, 5)]
        for a, b, expected in cases:
            with self.subTest(a=a, b=b):
                self.assertEqual(gcd(a, b), expected)


class TestPower(unittest.TestCase):
    def test_power(self):
        cases = [(2, 0, 1), (2, 1, 2), (2, 4, 16), (3, 3, 27), (5, 2, 25)]
        for base, exp, expected in cases:
            with self.subTest(base=base, exp=exp):
                self.assertEqual(power(base, exp), expected)


class TestFibonacci(unittest.TestCase):
    def test_fib(self):
        cases = [(0, 0), (1, 1), (2, 1), (5, 5), (8, 21), (10, 55)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(fibonacci(input), expected)


class TestFibonacciMemoized(unittest.TestCase):
    def test_fib_memo(self):
        cases = [(0, 0), (1, 1), (2, 1), (5, 5), (8, 21), (10, 55)]
        for input, expected in cases:
            with self.subTest(input=input):
                self.assertEqual(fibonacci_memoized(input), expected)


class TestComplex(unittest.TestCase):
    def test_add(self):
        cases = [
            ((3, 4), (1, 2), (4, 6)),
            ((5, -3), (-2, 7), (3, 4)),
            ((0, 0), (5, 3), (5, 3)),
        ]
        for c1, c2, expected in cases:
            with self.subTest(c1=c1, c2=c2):
                result = Complex(*c1).add(Complex(*c2))
                self.assertEqual((result.Real, result.Img), expected)

    def test_subtract(self):
        cases = [
            ((5, 7), (2, 3), (3, 4)),
            ((3, 4), (5, 2), (-2, 2)),
            ((5, 3), (0, 0), (5, 3)),
        ]
        for c1, c2, expected in cases:
            with self.subTest(c1=c1, c2=c2):
                result = Complex(*c1).subtract(Complex(*c2))
                self.assertEqual((result.Real, result.Img), expected)

    def test_multiply(self):
        cases = [
            ((2, 3), (4, 5), (-7, 22)),
            ((5, 3), (0, 0), (0, 0)),
            ((1, 0), (5, 3), (5, 3)),
        ]
        for c1, c2, expected in cases:
            with self.subTest(c1=c1, c2=c2):
                result = Complex(*c1).multiply(Complex(*c2))
                self.assertEqual((result.Real, result.Img), expected)


class TestRectangle(unittest.TestCase):
    def test_new_rectangle_validation(self):
        cases = [
            (5.0, 3.0, False),
            (0, 3.0, True),
            (5.0, 0, True),
            (-5.0, 3.0, True),
            (5.0, -3.0, True),
        ]
        for length, breadth, should_error in cases:
            with self.subTest(length=length, breadth=breadth):
                if should_error:
                    with self.assertRaises(ValueError):
                        Rectangle(length, breadth)
                else:
                    rect = Rectangle(length, breadth)
                    self.assertIsNotNone(rect)

    def test_area(self):
        self.assertEqual(Rectangle(5.0, 3.0).area(), 15.0)

    def test_perimeter(self):
        self.assertEqual(Rectangle(5.0, 3.0).perimeter(), 16.0)

    def test_set_length(self):
        rect = Rectangle(5.0, 3.0)
        rect.set_length(10.0)
        self.assertEqual(rect.Length, 10.0)
        with self.assertRaises(ValueError):
            rect.set_length(-5.0)

    def test_set_breadth(self):
        rect = Rectangle(5.0, 3.0)
        rect.set_breadth(7.0)
        self.assertEqual(rect.Breadth, 7.0)
        with self.assertRaises(ValueError):
            rect.set_breadth(0)


if __name__ == "__main__":
    unittest.main()
