"""Array manipulation functions in Python."""

def rearrange_array(arr: list[int]) -> list[int]:
    """Produces a new list where result[i] == i if i exists in arr, otherwise -1."""
    n = len(arr)
    result = [-1] * n
    for i in range(n):
        if 0 <= arr[i] < n:
            result[arr[i]] = arr[i]
    return result


def rearrange_array_in_place(arr: list[int]) -> None:
    """Rearranges arr in-place so that arr[i] == i wherever possible."""
    n = len(arr)
    for i in range(n):
        while arr[i] != -1 and arr[i] != i:
            target_idx = arr[i]
            if target_idx < 0 or target_idx >= n:
                break
            arr[i], arr[target_idx] = arr[target_idx], arr[i]
            if arr[i] == arr[target_idx]:
                break


def rotate_clockwise(arr: list[int]) -> list[int]:
    """Rotates a list one position to the right, returning a new list."""
    n = len(arr)
    if n == 0:
        return arr[:]
    result = [0] * n
    result[0] = arr[n - 1]
    result[1:] = arr[:n - 1]
    return result


def rotate_clockwise_in_place(arr: list[int]) -> None:
    """Rotates a list one position to the right in-place."""
    n = len(arr)
    if n == 0:
        return
    last = arr[n - 1]
    for i in range(n - 1, 0, -1):
        arr[i] = arr[i - 1]
    arr[0] = last


def reverse(arr: list[int]) -> list[int]:
    """Returns a new list with elements in reverse order."""
    return arr[::-1]


def reverse_in_place(arr: list[int]) -> None:
    """Reverses a list in-place using the two-pointer technique."""
    n = len(arr)
    for i in range(n // 2):
        arr[i], arr[n - 1 - i] = arr[n - 1 - i], arr[i]


def merge_sorted_arrays(a: list[int], m: int, b: list[int], n: int) -> None:
    """Merges sorted list b (length n) into sorted list a (length m + n) in-place."""
    i, j, k = m - 1, n - 1, m + n - 1
    while i >= 0 and j >= 0:
        if a[i] > b[j]:
            a[k] = a[i]
            i -= 1
        else:
            a[k] = b[j]
            j -= 1
        k -= 1

    while j >= 0:
        a[k] = b[j]
        j -= 1
        k -= 1


def find_max_average(arr: list[int], k: int) -> float:
    """Finds maximum average of any contiguous subarray of length k."""
    n = len(arr)
    if n < k or k <= 0:
        return 0.0

    current_sum = sum(arr[:k])
    max_sum = current_sum

    for i in range(k, n):
        current_sum = current_sum - arr[i - k] + arr[i]
        if current_sum > max_sum:
            max_sum = current_sum

    return float(max_sum) / float(k)


# Go compatibility aliases
RearrangeArray = rearrange_array
RearrangeArrayInPlace = rearrange_array_in_place
RotateClockwise = rotate_clockwise
RotateClockwiseInPlace = rotate_clockwise_in_place
Reverse = reverse
ReverseInPlace = reverse_in_place
MergeSortedArrays = merge_sorted_arrays
FindMaxAverage = find_max_average
