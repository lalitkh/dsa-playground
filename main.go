package main

import (
	"fmt"

	"github.com/lalitkh/playground/algorithms"
	"github.com/lalitkh/playground/arrays"
	"github.com/lalitkh/playground/datastructures"
	"github.com/lalitkh/playground/geometry"
	"github.com/lalitkh/playground/math"
	"github.com/lalitkh/playground/strings"
)

func main() {
	fmt.Println("=== Go Playground - Converted from C/C++ ===")

	demonstrateLinkedList()
	demonstrateStack()
	demonstrateQueue()
	demonstrateSorting()
	demonstrateSearch()
	demonstrateMath()
	demonstrateStrings()
	demonstrateArrays()
	demonstrateGeometry()
	demonstrateBitwise()
}

func demonstrateLinkedList() {
	fmt.Println("--- Linked List Demo ---")
	arr := []int{9, 7, 1, 3}
	ll := datastructures.NewLinkedList(arr)

	fmt.Print("Linked List: ")
	ll.Display()

	fmt.Printf("Sum: %d\n", ll.Sum())
	fmt.Printf("Count: %d\n", ll.Count())

	fmt.Print("Recursive Display: ")
	ll.RecursiveDisplay()

	fmt.Print("Recursive Reverse Display: ")
	ll.RecursiveReverseDisplay()
	fmt.Println()
}

func demonstrateStack() {
	fmt.Println("--- Stack Demo ---")

	arrayStack := datastructures.NewArrayStack(10)
	arrayStack.Push(6)
	arrayStack.Push(8)
	arrayStack.Push(9)
	arrayStack.Push(10)

	fmt.Printf("Array Stack: %v\n", arrayStack.ToSlice())

	if val, err := arrayStack.Peek(2); err == nil {
		fmt.Printf("Element at position 2: %d\n", val)
	}

	if val, err := arrayStack.Pop(); err == nil {
		fmt.Printf("Popped: %d\n", val)
	}
	fmt.Printf("Stack after pop: %v\n", arrayStack.ToSlice())

	llStack := datastructures.NewLinkedListStack()
	llStack.Push(6)
	llStack.Push(8)
	llStack.Push(4)
	llStack.Push(10)

	fmt.Printf("Linked List Stack: %v\n", llStack.ToSlice())

	if val, err := llStack.Pop(); err == nil {
		fmt.Printf("Popped from LL: %d\n", val)
	}
	fmt.Printf("Stack LL after pop: %v\n", llStack.ToSlice())
	fmt.Println()
}

func demonstrateQueue() {
	fmt.Println("--- Queue Demo ---")

	arrayQueue := datastructures.NewArrayQueue(10)
	arrayQueue.Enqueue(6)
	arrayQueue.Enqueue(8)
	arrayQueue.Enqueue(9)
	arrayQueue.Enqueue(10)

	fmt.Printf("Array Queue: %v\n", arrayQueue.ToSlice())

	if val, err := arrayQueue.Peek(); err == nil {
		fmt.Printf("Front element: %d\n", val)
	}

	if val, err := arrayQueue.Dequeue(); err == nil {
		fmt.Printf("Dequeued: %d\n", val)
	}
	fmt.Printf("Queue after dequeue: %v\n", arrayQueue.ToSlice())

	llQueue := datastructures.NewLinkedListQueue()
	llQueue.Enqueue(6)
	llQueue.Enqueue(8)
	llQueue.Enqueue(4)
	llQueue.Enqueue(10)

	fmt.Printf("Linked List Queue: %v\n", llQueue.ToSlice())

	if val, err := llQueue.Dequeue(); err == nil {
		fmt.Printf("Dequeued from LL: %d\n", val)
	}
	fmt.Printf("Queue LL after dequeue: %v\n", llQueue.ToSlice())
	fmt.Println()
}

func demonstrateSorting() {
	fmt.Println("--- Sorting Demo ---")

	arr1 := []int{8, 3, 5, 2, 4, 9, 1}
	fmt.Printf("Original: %v\n", arr1)
	algorithms.BubbleSort(arr1)
	fmt.Printf("Bubble Sort: %v\n", arr1)

	arr2 := []int{8, 3, 5, 2, 4, 9, 1}
	algorithms.InsertionSort(arr2)
	fmt.Printf("Insertion Sort: %v\n", arr2)

	arr3 := []int{8, 3, 5, 2, 4, 9, 1}
	algorithms.SelectionSort(arr3)
	fmt.Printf("Selection Sort: %v\n", arr3)
	fmt.Println()
}

func demonstrateSearch() {
	fmt.Println("--- Search Demo ---")

	arr := []int{1, 3, 5, 7, 9, 11, 13}
	key := 7

	if idx, found := algorithms.LinearSearch(arr, key); found {
		fmt.Printf("Linear Search: Found %d at index %d\n", key, idx)
	}

	if idx, found := algorithms.BinarySearch(arr, key); found {
		fmt.Printf("Binary Search: Found %d at index %d\n", key, idx)
	}

	if max, _ := algorithms.FindMax(arr); max > 0 {
		fmt.Printf("Max element: %d\n", max)
	}
	fmt.Println()
}

func demonstrateMath() {
	fmt.Println("--- Math Operations Demo ---")

	fmt.Printf("Factorial(5) = %d\n", math.Factorial(5))
	fmt.Printf("Sum of first 10 natural numbers = %d\n", math.SumOfNaturalNumbers(10))
	fmt.Printf("Is 6 perfect? %v\n", math.IsPerfectNumber(6))
	fmt.Printf("Is 2020 leap year? %v\n", math.IsLeapYear(2020))
	fmt.Printf("Is 17 prime? %v\n", math.IsPrime(17))
	fmt.Printf("GCD(54, 24) = %d\n", math.GCD(54, 24))
	fmt.Printf("Power(2, 10) = %d\n", math.Power(2, 10))
	fmt.Printf("Fibonacci(10) = %d\n", math.Fibonacci(10))
	fmt.Printf("Fibonacci series (10): %v\n", math.FibonacciSeries(10))
	fmt.Printf("Is 153 Armstrong? %v\n", math.IsArmstrong(153))
	fmt.Printf("Is 121 palindrome? %v\n", math.IsPalindrome(121))
	fmt.Printf("Reverse of 12345 = %d\n", math.ReverseNumber(12345))
	fmt.Println()
}

func demonstrateStrings() {
	fmt.Println("--- String Operations Demo ---")

	str := "Hello"
	fmt.Printf("Original: %s\n", str)
	fmt.Printf("Uppercase: %s\n", strings.ToUpperCase(str))
	fmt.Printf("Reversed: %s\n", strings.ReverseString(str))

	vowels, consonants := strings.CountVowelsConsonants(str)
	fmt.Printf("Vowels: %d, Consonants: %d\n", vowels, consonants)

	fmt.Printf("Is 'racecar' palindrome? %v\n", strings.IsPalindrome("racecar"))

	tokens := strings.Tokenize("x=10;y=20;z=30", ";")
	fmt.Printf("Tokenized: %v\n", tokens)

	merged := strings.MergeAlternately("abc", "def")
	fmt.Printf("Merge alternately 'abc' and 'def': %s\n", merged)
	fmt.Println()
}

func demonstrateArrays() {
	fmt.Println("--- Array Operations Demo ---")

	arr := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original: %v\n", arr)

	reversed := arrays.Reverse(arr)
	fmt.Printf("Reversed: %v\n", reversed)

	rotated := arrays.RotateClockwise(arr)
	fmt.Printf("Rotated clockwise: %v\n", rotated)

	rearranged := arrays.RearrangeArray([]int{-1, -1, 6, 1, 9, 3, 2, -1, 4, -1})
	fmt.Printf("Rearranged: %v\n", rearranged)

	avgArr := []int{1, 12, -5, -6, 50, 3}
	maxAvg := arrays.FindMaxAverage(avgArr, 4)
	fmt.Printf("Max average (k=4): %.2f\n", maxAvg)

	a := []int{1, 3, 5, 0, 0, 0}
	b := []int{2, 4, 6}
	arrays.MergeSortedArrays(a, 3, b, 3)
	fmt.Printf("Merged sorted arrays: %v\n", a)
	fmt.Println()
}

func demonstrateGeometry() {
	fmt.Println("--- Geometry Demo ---")

	if rect, err := geometry.NewRectangle(5.0, 3.0); err == nil {
		fmt.Printf("Rectangle (5x3) - Area: %.2f, Perimeter: %.2f\n",
			rect.Area(), rect.Perimeter())
	}

	c1 := geometry.NewComplex(3, 4)
	c2 := geometry.NewComplex(1, 2)
	sum := c1.Add(c2)
	fmt.Printf("Complex (%d+%di) + (%d+%di) = (%d+%di)\n",
		c1.Real, c1.Img, c2.Real, c2.Img, sum.Real, sum.Img)

	product := c1.Multiply(c2)
	fmt.Printf("Complex (%d+%di) * (%d+%di) = (%d+%di)\n",
		c1.Real, c1.Img, c2.Real, c2.Img, product.Real, product.Img)
	fmt.Println()
}

func demonstrateBitwise() {
	fmt.Println("--- Bitwise Operations Demo ---")

	result := algorithms.CalculateMaximum(5, 4)
	fmt.Printf("For n=5, k=4:\n")
	fmt.Printf("Max AND: %d\n", result.MaxAnd)
	fmt.Printf("Max OR: %d\n", result.MaxOr)
	fmt.Printf("Max XOR: %d\n", result.MaxXor)
	fmt.Println()
}
