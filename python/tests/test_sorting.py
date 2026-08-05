"""Tests for sorting algorithms."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from algo import bubble_sort, insertion_sort, selection_sort


class SortTestCase(unittest.TestCase):
    CASES = [
        ("Empty array", [], []),
        ("Single element", [5], [5]),
        ("Already sorted", [1, 2, 3, 4, 5], [1, 2, 3, 4, 5]),
        ("Reverse sorted", [5, 4, 3, 2, 1], [1, 2, 3, 4, 5]),
        ("Random order", [8, 3, 5, 2, 4, 9, 1], [1, 2, 3, 4, 5, 8, 9]),
        ("With duplicates", [3, 1, 4, 1, 5, 9, 2, 6], [1, 1, 2, 3, 4, 5, 6, 9]),
    ]


class TestBubbleSort(SortTestCase):
    def test_bubble_sort(self):
        for name, arr, expected in self.CASES:
            with self.subTest(name=name):
                arr = arr[:]
                bubble_sort(arr)
                self.assertEqual(arr, expected)


class TestInsertionSort(SortTestCase):
    def test_insertion_sort(self):
        for name, arr, expected in self.CASES:
            with self.subTest(name=name):
                arr = arr[:]
                insertion_sort(arr)
                self.assertEqual(arr, expected)


class TestSelectionSort(SortTestCase):
    def test_selection_sort(self):
        for name, arr, expected in self.CASES:
            with self.subTest(name=name):
                arr = arr[:]
                selection_sort(arr)
                self.assertEqual(arr, expected)


if __name__ == "__main__":
    unittest.main()
