"""Tests for bitwise functions."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from algo import calculate_maximum


class TestCalculateMaximum(unittest.TestCase):
    def test_calculate_maximum(self):
        cases = [
            ("n=5, k=4", 5, 4, 2, 3, 3),
            ("n=8, k=5", 8, 5, 4, 3, 4),
            ("n=3, k=3", 3, 3, 2, 0, 2),
        ]
        for name, n, k, expected_and, expected_or, expected_xor in cases:
            with self.subTest(name=name):
                result = calculate_maximum(n, k)
                self.assertEqual(result.MaxAnd, expected_and)
                self.assertEqual(result.MaxOr, expected_or)
                self.assertEqual(result.MaxXor, expected_xor)


if __name__ == "__main__":
    unittest.main()
