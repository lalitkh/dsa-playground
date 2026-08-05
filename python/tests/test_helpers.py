"""Tests for helper functions."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import find_gcd


class TestFindGCD(unittest.TestCase):
    def test_find_gcd(self):
        cases = [
            ("Basic case", 54, 24, 6),
            ("Coprime numbers", 17, 19, 1),
            ("Same numbers", 50, 50, 50),
            ("With zero", 0, 5, 5),
            ("Negative numbers", -12, 8, 4),
            ("Both negative", -54, -24, 6),
        ]
        for name, a, b, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(find_gcd(a, b), expected)


if __name__ == "__main__":
    unittest.main()
