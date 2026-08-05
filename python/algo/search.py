"""Search algorithms in Python: Linear Search, Binary Search, Find Max."""

def linear_search(arr: list[int], key: int) -> tuple[int, bool]:
    """Scans arr from left to right looking for key. Returns (index, found)."""
    for i, val in enumerate(arr):
        if val == key:
            return i, True
    return -1, False


def binary_search(arr: list[int], key: int) -> tuple[int, bool]:
    """Searches a sorted list for key using binary search. Returns (index, found)."""
    low, high = 0, len(arr) - 1

    while low <= high:
        mid = low + (high - low) // 2
        if arr[mid] == key:
            return mid, True
        elif arr[mid] > key:
            high = mid - 1
        else:
            low = mid + 1

    return -1, False


def find_max(arr: list[int]) -> tuple[int, Exception | None]:
    """Returns the maximum value in a list of integers."""
    if len(arr) == 0:
        return 0, None

    maximum = arr[0]
    for val in arr[1:]:
        if val > maximum:
            maximum = val
    return maximum, None


# Go compatibility aliases
LinearSearch = linear_search
BinarySearch = binary_search
FindMax = find_max
