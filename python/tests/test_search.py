"""Tests for search algorithms."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from algo import linear_search, binary_search, find_max


class TestLinearSearch(unittest.TestCase):
    def setUp(self):
        self.cases = [
            ("Found at beginning", [1, 2, 3, 4, 5], 1, 0, True),
            ("Found at end", [1, 2, 3, 4, 5], 5, 4, True),
            ("Found in middle", [1, 2, 3, 4, 5], 3, 2, True),
            ("Not found", [1, 2, 3, 4, 5], 10, -1, False),
            ("Empty array", [], 5, -1, False),
        ]

    def test_linear_search(self):
        for name, arr, key, expected_index, expected_found in self.cases:
            with self.subTest(name=name):
                index, found = linear_search(arr, key)
                self.assertEqual(index, expected_index)
                self.assertEqual(found, expected_found)


class TestBinarySearch(unittest.TestCase):
    def setUp(self):
        self.cases = [
            ("Found at beginning", [1, 2, 3, 4, 5], 1, 0, True),
            ("Found at end", [1, 2, 3, 4, 5], 5, 4, True),
            ("Found in middle", [1, 2, 3, 4, 5], 3, 2, True),
            ("Not found", [1, 2, 3, 4, 5], 10, -1, False),
            ("Empty array", [], 5, -1, False),
        ]

    def test_binary_search(self):
        for name, arr, key, expected_index, expected_found in self.cases:
            with self.subTest(name=name):
                index, found = binary_search(arr, key)
                self.assertEqual(index, expected_index)
                self.assertEqual(found, expected_found)


class TestFindMax(unittest.TestCase):
    def setUp(self):
        self.cases = [
            ("Positive numbers", [1, 5, 3, 9, 2], 9),
            ("Negative numbers", [-5, -1, -10, -3], -1),
            ("Mixed numbers", [-5, 10, -3, 20, 0], 20),
            ("Single element", [42], 42),
            ("Empty array", [], 0),
        ]

    def test_find_max(self):
        for name, arr, expected in self.cases:
            with self.subTest(name=name):
                max_val, _ = find_max(arr)
                self.assertEqual(max_val, expected)


if __name__ == "__main__":
    unittest.main()
