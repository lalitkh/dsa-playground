"""Tests for array functions."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import (
    rearrange_array,
    rotate_clockwise,
    rotate_clockwise_in_place,
    reverse,
    reverse_in_place,
    merge_sorted_arrays,
    find_max_average,
)


class TestRearrangeArray(unittest.TestCase):
    def test_rearrange(self):
        cases = [
            ("Basic case", [-1, -1, 6, 1, 9, 3, 2, -1, 4, -1], [-1, 1, 2, 3, 4, -1, 6, -1, -1, 9]),
            ("All present", [0, 1, 2, 3, 4], [0, 1, 2, 3, 4]),
            ("None present", [5, 6, 7, 8, 9], [-1, -1, -1, -1, -1]),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(rearrange_array(arr), expected)


class TestRotateClockwise(unittest.TestCase):
    def test_rotate(self):
        cases = [
            ("Basic case", [1, 2, 3, 4, 5], [5, 1, 2, 3, 4]),
            ("Single element", [1], [1]),
            ("Two elements", [1, 2], [2, 1]),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(rotate_clockwise(arr), expected)


class TestRotateClockwiseInPlace(unittest.TestCase):
    def test_rotate_in_place(self):
        cases = [
            ("Basic case", [1, 2, 3, 4, 5], [5, 1, 2, 3, 4]),
            ("Single element", [1], [1]),
            ("Two elements", [1, 2], [2, 1]),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                arr = arr[:]
                rotate_clockwise_in_place(arr)
                self.assertEqual(arr, expected)


class TestReverse(unittest.TestCase):
    def test_reverse(self):
        cases = [
            ("Basic case", [1, 2, 3, 4, 5], [5, 4, 3, 2, 1]),
            ("Single element", [1], [1]),
            ("Empty array", [], []),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(reverse(arr), expected)


class TestReverseInPlace(unittest.TestCase):
    def test_reverse_in_place(self):
        cases = [
            ("Basic case", [1, 2, 3, 4, 5], [5, 4, 3, 2, 1]),
            ("Single element", [1], [1]),
            ("Empty array", [], []),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                arr = arr[:]
                reverse_in_place(arr)
                self.assertEqual(arr, expected)


class TestMergeSortedArrays(unittest.TestCase):
    def test_merge(self):
        cases = [
            ("Basic case", [1, 3, 5, 0, 0, 0], 3, [2, 4, 6], 3, [1, 2, 3, 4, 5, 6]),
            ("Empty b", [1, 2, 3], 3, [], 0, [1, 2, 3]),
            ("Empty a", [0, 0, 0], 0, [1, 2, 3], 3, [1, 2, 3]),
        ]
        for name, a, m, b, n, expected in cases:
            with self.subTest(name=name):
                a = a[:]
                merge_sorted_arrays(a, m, b, n)
                self.assertEqual(a, expected)


class TestFindMaxAverage(unittest.TestCase):
    def test_find_max_average(self):
        cases = [
            ("Basic case", [1, 12, -5, -6, 50, 3], 4, 12.75),
            ("All same", [5, 5, 5, 5, 5], 3, 5.0),
            ("Negative numbers", [-1, -2, -3, -4, -5], 2, -1.5),
        ]
        for name, arr, k, expected in cases:
            with self.subTest(name=name):
                self.assertEqual(find_max_average(arr, k), expected)


if __name__ == "__main__":
    unittest.main()
