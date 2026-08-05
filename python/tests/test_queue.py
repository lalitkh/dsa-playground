"""Tests for queue implementations."""

import unittest

import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from ds import ArrayQueue, LinkedListQueue


class TestArrayQueueEnqueueDequeue(unittest.TestCase):
    def test_enqueue_dequeue(self):
        queue = ArrayQueue(5)
        queue.enqueue(10)
        queue.enqueue(20)
        queue.enqueue(30)

        self.assertEqual(queue.dequeue(), 10)
        self.assertEqual(queue.dequeue(), 20)


class TestArrayQueueOverflow(unittest.TestCase):
    def test_overflow(self):
        queue = ArrayQueue(2)
        queue.enqueue(10)
        queue.enqueue(20)
        with self.assertRaises(ValueError):
            queue.enqueue(30)


class TestArrayQueueUnderflow(unittest.TestCase):
    def test_underflow(self):
        queue = ArrayQueue(5)
        with self.assertRaises(ValueError):
            queue.dequeue()


class TestArrayQueuePeek(unittest.TestCase):
    def test_peek(self):
        queue = ArrayQueue(5)
        queue.enqueue(10)
        queue.enqueue(20)
        queue.enqueue(30)

        self.assertEqual(queue.peek(), 10)
        self.assertEqual(queue.size(), 3)


class TestArrayQueueCircularWrap(unittest.TestCase):
    def test_circular_wrap(self):
        queue = ArrayQueue(3)
        queue.enqueue(10)
        queue.enqueue(20)
        queue.enqueue(30)

        queue.dequeue()
        queue.dequeue()

        queue.enqueue(40)
        queue.enqueue(50)

        self.assertEqual(queue.to_slice(), [30, 40, 50])


class TestArrayQueueToSlice(unittest.TestCase):
    def test_to_slice(self):
        queue = ArrayQueue(5)
        queue.enqueue(1)
        queue.enqueue(2)
        queue.enqueue(3)

        self.assertEqual(queue.to_slice(), [1, 2, 3])


class TestLinkedListQueueEnqueueDequeue(unittest.TestCase):
    def test_enqueue_dequeue(self):
        queue = LinkedListQueue()
        queue.enqueue(10)
        queue.enqueue(20)
        queue.enqueue(30)

        self.assertEqual(queue.dequeue(), 10)
        self.assertEqual(queue.dequeue(), 20)
        self.assertEqual(queue.dequeue(), 30)


class TestLinkedListQueueEmpty(unittest.TestCase):
    def test_empty(self):
        queue = LinkedListQueue()
        self.assertTrue(queue.is_empty())

        queue.enqueue(10)
        self.assertFalse(queue.is_empty())

        queue.dequeue()
        self.assertTrue(queue.is_empty())


class TestLinkedListQueuePeek(unittest.TestCase):
    def test_peek(self):
        queue = LinkedListQueue()
        queue.enqueue(10)
        queue.enqueue(20)

        self.assertEqual(queue.peek(), 10)


class TestLinkedListQueueToSlice(unittest.TestCase):
    def test_to_slice(self):
        queue = LinkedListQueue()
        queue.enqueue(1)
        queue.enqueue(2)
        queue.enqueue(3)

        self.assertEqual(queue.to_slice(), [1, 2, 3])


if __name__ == "__main__":
    unittest.main()
