"""Queue implementations in Python: ArrayQueue and LinkedListQueue."""

class ArrayQueue:
    """Fixed-size, circular-array-backed FIFO queue."""
    def __init__(self, size: int):
        self._data = [0] * size
        self._front = -1
        self._rear = -1
        self._count = 0
        self._size = size

    def enqueue(self, x: int) -> None:
        """Adds element x to the rear of the queue."""
        if self._count == self._size:
            raise ValueError("queue is full")
        if self._front == -1:
            self._front = 0
        self._rear = (self._rear + 1) % self._size
        self._data[self._rear] = x
        self._count += 1

    def dequeue(self) -> int:
        """Removes and returns the element at the front of the queue."""
        if self._count == 0:
            raise ValueError("queue is empty")
        value = self._data[self._front]
        self._front = (self._front + 1) % self._size
        self._count -= 1
        if self._count == 0:
            self._front = -1
            self._rear = -1
        return value

    def peek(self) -> int:
        """Returns the element at the front of the queue without removing it."""
        if self._count == 0:
            raise ValueError("queue is empty")
        return self._data[self._front]

    def is_empty(self) -> bool:
        """Reports whether the queue contains no elements."""
        return self._count == 0

    def is_full(self) -> bool:
        """Reports whether the queue has reached its maximum capacity."""
        return self._count == self._size

    def size(self) -> int:
        """Returns the current number of elements in the queue."""
        return self._count

    def to_slice(self) -> list[int]:
        """Returns the queue contents as a list ordered from front to rear."""
        result = []
        idx = self._front
        for _ in range(self._count):
            result.append(self._data[idx])
            idx = (idx + 1) % self._size
        return result

    # Go compatibility aliases
    Enqueue = enqueue
    Dequeue = dequeue
    Peek = peek
    IsEmpty = is_empty
    IsFull = is_full
    Size = size
    ToSlice = to_slice


class QueueNode:
    """Single element in a linked-list-based queue."""
    def __init__(self, data: int, next_node: 'QueueNode' = None):
        self.data = data
        self.next = next_node


class LinkedListQueue:
    """Dynamically-sized, linked-list-backed FIFO queue."""
    def __init__(self):
        self.front = None
        self.rear = None

    def enqueue(self, x: int) -> None:
        """Adds element x to the rear of the queue."""
        new_node = QueueNode(x)
        if self.rear is None:
            self.front = new_node
            self.rear = new_node
            return
        self.rear.next = new_node
        self.rear = new_node

    def dequeue(self) -> int:
        """Removes and returns the element at the front of the queue."""
        if self.front is None:
            raise ValueError("queue is empty")
        value = self.front.data
        self.front = self.front.next
        if self.front is None:
            self.rear = None
        return value

    def peek(self) -> int:
        """Returns the element at the front of the queue without removing it."""
        if self.front is None:
            raise ValueError("queue is empty")
        return self.front.data

    def is_empty(self) -> bool:
        """Reports whether the queue contains no elements."""
        return self.front is None

    def to_slice(self) -> list[int]:
        """Returns the queue contents as a list ordered from front to rear."""
        result = []
        current = self.front
        while current is not None:
            result.append(current.data)
            current = current.next
        return result

    # Go compatibility aliases
    Enqueue = enqueue
    Dequeue = dequeue
    Peek = peek
    IsEmpty = is_empty
    ToSlice = to_slice
