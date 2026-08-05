"""Tests for stack implementations."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import ArrayStack, LinkedListStack


class TestArrayStackPushPop(unittest.TestCase):
    def test_push_pop(self):
        stack = ArrayStack(5)
        stack.push(10)
        stack.push(20)
        stack.push(30)

        self.assertEqual(stack.pop(), 30)
        self.assertEqual(stack.pop(), 20)


class TestArrayStackOverflow(unittest.TestCase):
    def test_overflow(self):
        stack = ArrayStack(2)
        stack.push(10)
        stack.push(20)
        with self.assertRaises(ValueError):
            stack.push(30)


class TestArrayStackUnderflow(unittest.TestCase):
    def test_underflow(self):
        stack = ArrayStack(5)
        with self.assertRaises(ValueError):
            stack.pop()


class TestArrayStackPeek(unittest.TestCase):
    def test_peek(self):
        stack = ArrayStack(5)
        stack.push(10)
        stack.push(20)
        stack.push(30)

        self.assertEqual(stack.peek(1), 30)
        self.assertEqual(stack.peek(2), 20)


class TestLinkedListStackPushPop(unittest.TestCase):
    def test_push_pop(self):
        stack = LinkedListStack()
        stack.push(10)
        stack.push(20)
        stack.push(30)

        self.assertEqual(stack.pop(), 30)
        self.assertEqual(stack.pop(), 20)
        self.assertEqual(stack.pop(), 10)


class TestLinkedListStackEmpty(unittest.TestCase):
    def test_empty(self):
        stack = LinkedListStack()
        self.assertTrue(stack.is_empty())

        stack.push(10)
        self.assertFalse(stack.is_empty())

        stack.pop()
        self.assertTrue(stack.is_empty())


if __name__ == "__main__":
    unittest.main()
