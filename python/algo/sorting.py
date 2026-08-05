"""Sorting algorithms in Python: Bubble Sort, Insertion Sort, Selection Sort."""

def bubble_sort(arr: list[int]) -> None:
    """Sorts a list of integers in ascending order using bubble sort."""
    n = len(arr)
    for i in range(n - 1):
        swapped = False
        for j in range(n - 1 - i):
            if arr[j + 1] < arr[j]:
                arr[j], arr[j + 1] = arr[j + 1], arr[j]
                swapped = True
        if not swapped:
            break


def insertion_sort(arr: list[int]) -> None:
    """Sorts a list of integers in ascending order using insertion sort."""
    n = len(arr)
    for i in range(1, n):
        key = arr[i]
        j = i - 1
        while j >= 0 and arr[j] > key:
            arr[j + 1] = arr[j]
            j -= 1
        arr[j + 1] = key


def selection_sort(arr: list[int]) -> None:
    """Sorts a list of integers in ascending order using selection sort."""
    n = len(arr)
    for i in range(n - 1):
        min_idx = i
        for j in range(i + 1, n):
            if arr[j] < arr[min_idx]:
                min_idx = j
        arr[i], arr[min_idx] = arr[min_idx], arr[i]


# Go compatibility aliases
BubbleSort = bubble_sort
InsertionSort = insertion_sort
SelectionSort = selection_sort
