"""Stack implementations in Python: ArrayStack and LinkedListStack."""

class ArrayStack:
    """Fixed-size, array-backed LIFO stack."""
    def __init__(self, size: int):
        self._data = [0] * size
        self._top = -1
        self._size = size

    def push(self, x: int) -> None:
        """Adds element x to the top of the stack."""
        if self.is_full():
            raise ValueError("stack is full")
        self._top += 1
        self._data[self._top] = x

    def pop(self) -> int:
        """Removes and returns the element at the top of the stack."""
        if self.is_empty():
            raise ValueError("stack is empty")
        value = self._data[self._top]
        self._top -= 1
        return value

    def peek(self, pos: int) -> int:
        """Returns the element at the given 1-based position from the top."""
        index = self._top - pos + 1
        if index < 0 or index > self._top:
            raise ValueError("invalid stack position")
        return self._data[index]

    def is_empty(self) -> bool:
        """Reports whether the stack contains no elements."""
        return self._top == -1

    def is_full(self) -> bool:
        """Reports whether the stack has reached maximum capacity."""
        return self._top == self._size - 1

    def size(self) -> int:
        """Returns the current number of elements in the stack."""
        return self._top + 1

    def to_slice(self) -> list[int]:
        """Returns the stack contents ordered from top to bottom."""
        return [self._data[i] for i in range(self._top, -1, -1)]

    # Go compatibility aliases
    Push = push
    Pop = pop
    Peek = peek
    IsEmpty = is_empty
    IsFull = is_full
    Size = size
    ToSlice = to_slice


class StackNode:
    """Single element in a linked-list-based stack."""
    def __init__(self, data: int, next_node: 'StackNode' = None):
        self.data = data
        self.next = next_node


class LinkedListStack:
    """Dynamically-sized, linked-list-backed LIFO stack."""
    def __init__(self):
        self.top = None

    def push(self, x: int) -> None:
        """Adds element x to the top of the stack."""
        new_node = StackNode(x, self.top)
        self.top = new_node

    def pop(self) -> int:
        """Removes and returns the element at the top of the stack."""
        if self.is_empty():
            raise ValueError("stack is empty")
        value = self.top.data
        self.top = self.top.next
        return value

    def is_empty(self) -> bool:
        """Reports whether the stack contains no elements."""
        return self.top is None

    def peek(self) -> int:
        """Returns the element at the top of the stack without removing it."""
        if self.is_empty():
            raise ValueError("stack is empty")
        return self.top.data

    def to_slice(self) -> list[int]:
        """Returns the stack contents ordered from top to bottom."""
        result = []
        current = self.top
        while current is not None:
            result.append(current.data)
            current = current.next
        return result

    # Go compatibility aliases
    Push = push
    Pop = pop
    Peek = peek
    IsEmpty = is_empty
    ToSlice = to_slice
