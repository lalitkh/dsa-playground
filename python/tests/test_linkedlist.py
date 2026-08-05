"""Tests for linked list data structure."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import LinkedList


class TestNewLinkedList(unittest.TestCase):
    def test_new_linked_list(self):
        cases = [
            ("Empty array", [], []),
            ("Single element", [5], [5]),
            ("Multiple elements", [1, 2, 3, 4, 5], [1, 2, 3, 4, 5]),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                ll = LinkedList(arr)
                if len(expected) == 0:
                    self.assertIsNone(ll.head)
                current = ll.head
                for i, expected_val in enumerate(expected):
                    self.assertIsNotNone(current, f"List ended prematurely at index {i}")
                    self.assertEqual(current.data, expected_val)
                    current = current.next
                self.assertIsNone(current)


class TestLinkedListCount(unittest.TestCase):
    def test_count(self):
        cases = [
            ("Empty list", [], 0),
            ("Single element", [5], 1),
            ("Multiple elements", [1, 2, 3, 4, 5], 5),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                ll = LinkedList(arr)
                self.assertEqual(ll.count(), expected)


class TestLinkedListSum(unittest.TestCase):
    def test_sum(self):
        cases = [
            ("Empty list", [], 0),
            ("Single element", [5], 5),
            ("Multiple elements", [1, 2, 3, 4, 5], 15),
            ("With negatives", [-1, 2, -3, 4], 2),
        ]
        for name, arr, expected in cases:
            with self.subTest(name=name):
                ll = LinkedList(arr)
                self.assertEqual(ll.sum(), expected)


if __name__ == "__main__":
    unittest.main()
