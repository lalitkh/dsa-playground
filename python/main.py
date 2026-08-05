"""Demo driver script in Python, corresponding to main.go."""

import sys
import os

# Add current directory to python path
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

import ds
import algo

def main():
    print("=== Python Playground - Converted from Go ===")
    demonstrate_linked_list()
    demonstrate_stack()
    demonstrate_queue()
    demonstrate_sorting()
    demonstrate_search()
    demonstrate_math()
    demonstrate_strings()
    demonstrate_arrays()
    demonstrate_geometry()
    demonstrate_bitwise()


def demonstrate_linked_list():
    print("--- Linked List Demo ---")
    arr = [9, 7, 1, 3]
    ll = ds.LinkedList(arr)

    print("Linked List: ", end="")
    ll.display()

    print(f"Sum: {ll.sum()}")
    print(f"Count: {ll.count()}")

    print("Recursive Display: ", end="")
    ll.recursive_display()

    print("Recursive Reverse Display: ", end="")
    ll.recursive_reverse_display()
    print()


def demonstrate_stack():
    print("--- Stack Demo ---")

    array_stack = ds.ArrayStack(10)
    array_stack.push(6)
    array_stack.push(8)
    array_stack.push(9)
    array_stack.push(10)

    print(f"Array Stack: {array_stack.to_slice()}")

    try:
        val = array_stack.peek(2)
        print(f"Element at position 2: {val}")
    except ValueError as e:
        pass

    try:
        val = array_stack.pop()
        print(f"Popped: {val}")
    except ValueError as e:
        pass
    print(f"Stack after pop: {array_stack.to_slice()}")

    ll_stack = ds.LinkedListStack()
    ll_stack.push(6)
    ll_stack.push(8)
    ll_stack.push(4)
    ll_stack.push(10)

    print(f"Linked List Stack: {ll_stack.to_slice()}")

    try:
        val = ll_stack.pop()
        print(f"Popped from LL: {val}")
    except ValueError as e:
        pass
    print(f"Stack LL after pop: {ll_stack.to_slice()}")
    print()


def demonstrate_queue():
    print("--- Queue Demo ---")

    array_queue = ds.ArrayQueue(10)
    array_queue.enqueue(6)
    array_queue.enqueue(8)
    array_queue.enqueue(9)
    array_queue.enqueue(10)

    print(f"Array Queue: {array_queue.to_slice()}")

    try:
        val = array_queue.peek()
        print(f"Front element: {val}")
    except ValueError as e:
        pass

    try:
        val = array_queue.dequeue()
        print(f"Dequeued: {val}")
    except ValueError as e:
        pass
    print(f"Queue after dequeue: {array_queue.to_slice()}")

    ll_queue = ds.LinkedListQueue()
    ll_queue.enqueue(6)
    ll_queue.enqueue(8)
    ll_queue.enqueue(4)
    ll_queue.enqueue(10)

    print(f"Linked List Queue: {ll_queue.to_slice()}")

    try:
        val = ll_queue.dequeue()
        print(f"Dequeued from LL: {val}")
    except ValueError as e:
        pass
    print(f"Queue LL after dequeue: {ll_queue.to_slice()}")
    print()


def demonstrate_sorting():
    print("--- Sorting Demo ---")

    arr1 = [8, 3, 5, 2, 4, 9, 1]
    print(f"Original: {arr1}")
    algo.bubble_sort(arr1)
    print(f"Bubble Sort: {arr1}")

    arr2 = [8, 3, 5, 2, 4, 9, 1]
    algo.insertion_sort(arr2)
    print(f"Insertion Sort: {arr2}")

    arr3 = [8, 3, 5, 2, 4, 9, 1]
    algo.selection_sort(arr3)
    print(f"Selection Sort: {arr3}")
    print()


def demonstrate_search():
    print("--- Search Demo ---")

    arr = [1, 3, 5, 7, 9, 11, 13]
    key = 7

    idx, found = algo.linear_search(arr, key)
    if found:
        print(f"Linear Search: Found {key} at index {idx}")

    idx, found = algo.binary_search(arr, key)
    if found:
        print(f"Binary Search: Found {key} at index {idx}")

    max_val, _ = algo.find_max(arr)
    if max_val > 0:
        print(f"Max element: {max_val}")
    print()


def demonstrate_math():
    print("--- Math Operations Demo ---")

    print(f"Factorial(5) = {algo.factorial(5)}")
    print(f"Sum of first 10 natural numbers = {algo.sum_of_natural_numbers(10)}")
    print(f"Is 6 perfect? {algo.is_perfect_number(6)}")
    print(f"Is 2020 leap year? {algo.is_leap_year(2020)}")
    print(f"Is 17 prime? {algo.is_prime(17)}")
    print(f"GCD(54, 24) = {algo.gcd(54, 24)}")
    print(f"Power(2, 10) = {algo.power(2, 10)}")
    print(f"Fibonacci(10) = {algo.fibonacci(10)}")
    print(f"Fibonacci series (10): {algo.fibonacci_series(10)}")
    print(f"Is 153 Armstrong? {algo.is_armstrong(153)}")
    print(f"Is 121 palindrome? {algo.is_palindrome(121)}")
    print(f"Reverse of 12345 = {algo.reverse_number(12345)}")
    print()


def demonstrate_strings():
    print("--- String Operations Demo ---")

    s = "Hello"
    print(f"Original: {s}")
    print(f"Uppercase: {ds.to_upper_case(s)}")
    print(f"Reversed: {ds.reverse_string(s)}")

    vowels, consonants = ds.count_vowels_consonants(s)
    print(f"Vowels: {vowels}, Consonants: {consonants}")

    print(f"Is 'racecar' palindrome? {ds.is_string_palindrome('racecar')}")

    tokens = ds.tokenize("x=10;y=20;z=30", ";")
    print(f"Tokenized: {tokens}")

    merged = ds.merge_alternately("abc", "def")
    print(f"Merge alternately 'abc' and 'def': {merged}")
    print()


def demonstrate_arrays():
    print("--- Array Operations Demo ---")

    arr = [1, 2, 3, 4, 5]
    print(f"Original: {arr}")

    reversed_arr = ds.reverse(arr)
    print(f"Reversed: {reversed_arr}")

    rotated = ds.rotate_clockwise(arr)
    print(f"Rotated clockwise: {rotated}")

    rearranged = ds.rearrange_array([-1, -1, 6, 1, 9, 3, 2, -1, 4, -1])
    print(f"Rearranged: {rearranged}")

    avg_arr = [1, 12, -5, -6, 50, 3]
    max_avg = ds.find_max_average(avg_arr, 4)
    print(f"Max average (k=4): {max_avg:.2f}")

    a = [1, 3, 5, 0, 0, 0]
    b = [2, 4, 6]
    ds.merge_sorted_arrays(a, 3, b, 3)
    print(f"Merged sorted arrays: {a}")
    print()


def demonstrate_geometry():
    print("--- Geometry Demo ---")

    try:
        rect = algo.NewRectangle(5.0, 3.0)
        print(f"Rectangle (5x3) - Area: {rect.area():.2f}, Perimeter: {rect.perimeter():.2f}")
    except ValueError:
        pass

    c1 = algo.NewComplex(3, 4)
    c2 = algo.NewComplex(1, 2)
    c_sum = c1.add(c2)
    print(f"Complex ({c1.Real}+{c1.Img}i) + ({c2.Real}+{c2.Img}i) = ({c_sum.Real}+{c_sum.Img}i)")

    product = c1.multiply(c2)
    print(f"Complex ({c1.Real}+{c1.Img}i) * ({c2.Real}+{c2.Img}i) = ({product.Real}+{product.Img}i)")
    print()


def demonstrate_bitwise():
    print("--- Bitwise Operations Demo ---")

    result = algo.calculate_maximum(5, 4)
    print("For n=5, k=4:")
    print(f"Max AND: {result.MaxAnd}")
    print(f"Max OR: {result.MaxOr}")
    print(f"Max XOR: {result.MaxXor}")
    print()


if __name__ == "__main__":
    main()
