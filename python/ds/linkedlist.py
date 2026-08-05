"""Singly linked list implementation in Python."""

class Node:
    """Node represents a single element in a singly linked list."""
    def __init__(self, data: int, next_node: 'Node' = None):
        self.data = data
        self.next = next_node


class LinkedList:
    """LinkedList represents a singly linked list with a reference to the head node."""
    def __init__(self, arr: list[int] = None):
        self.head = None
        if arr:
            if len(arr) == 0:
                return
            self.head = Node(arr[0])
            current = self.head
            for val in arr[1:]:
                current.next = Node(val)
                current = current.next

    def display(self) -> None:
        """Prints all node values in order from head to tail."""
        current = self.head
        output = []
        while current is not None:
            output.append(str(current.data))
            current = current.next
        if output:
            print(" ".join(output) + " ")
        else:
            print()

    def recursive_display(self) -> None:
        """Prints all node values from head to tail using recursion."""
        self._recursive_display_helper(self.head)
        print()

    def _recursive_display_helper(self, node: Node) -> None:
        if node is not None:
            print(f"{node.data} ", end="")
            self._recursive_display_helper(node.next)

    def recursive_reverse_display(self) -> None:
        """Prints all node values from tail to head using recursion."""
        self._recursive_reverse_display_helper(self.head)
        print()

    def _recursive_reverse_display_helper(self, node: Node) -> None:
        if node is not None:
            self._recursive_reverse_display_helper(node.next)
            print(f"{node.data} ", end="")

    def count(self) -> int:
        """Returns the total number of nodes in the linked list."""
        cnt = 0
        current = self.head
        while current is not None:
            cnt += 1
            current = current.next
        return cnt

    def sum(self) -> int:
        """Returns the sum of all node values in the linked list."""
        s = 0
        current = self.head
        while current is not None:
            s += current.data
            current = current.next
        return s
