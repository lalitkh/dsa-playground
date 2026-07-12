# DSA Playground

A hands-on Go codebase covering fundamental data structures, algorithms, and common programming problems.

---

## Project Structure

```
dsa-playground/
├── main.go              # Demo runner showcasing all implementations
├── ds/                  # Data structures, array/string operations, helpers
└── algo/                # Sorting, searching, bitwise, math, and geometry algorithms
```

---

## Index

### Data Structures — `ds/`

| Topic | File | Functions |
|-------|------|-----------|
| Singly Linked List | [linkedlist.go](ds/linkedlist.go) | `NewLinkedList`, `Display`, `RecursiveDisplay`, `RecursiveReverseDisplay`, `Count`, `Sum` |
| Array Stack (Fixed-Size) | [stack.go](ds/stack.go) | `NewArrayStack`, `Push`, `Pop`, `Peek`, `IsEmpty`, `IsFull`, `Size`, `ToSlice` |
| Linked List Stack (Dynamic) | [stack.go](ds/stack.go) | `NewLinkedListStack`, `Push`, `Pop`, `Peek`, `IsEmpty`, `ToSlice` |
| Array Queue (Circular) | [queue.go](ds/queue.go) | `NewArrayQueue`, `Enqueue`, `Dequeue`, `Peek`, `IsEmpty`, `IsFull`, `Size`, `ToSlice` |
| Linked List Queue (Dynamic) | [queue.go](ds/queue.go) | `NewLinkedListQueue`, `Enqueue`, `Dequeue`, `Peek`, `IsEmpty`, `ToSlice` |

### Array Operations — `ds/`

| Topic | File | Functions |
|-------|------|-----------|
| Rearrange Array | [arrays.go](ds/arrays.go) | `RearrangeArray`, `RearrangeArrayInPlace` |
| Rotate Clockwise | [arrays.go](ds/arrays.go) | `RotateClockwise`, `RotateClockwiseInPlace` |
| Reverse Array | [arrays.go](ds/arrays.go) | `Reverse`, `ReverseInPlace` |
| Merge Sorted Arrays | [arrays.go](ds/arrays.go) | `MergeSortedArrays` |
| Sliding Window — Max Average | [arrays.go](ds/arrays.go) | `FindMaxAverage` |

### String Operations — `ds/`

| Topic | File | Functions |
|-------|------|-----------|
| Uppercase Conversion | [strings.go](ds/strings.go) | `ToUpperCase` |
| Vowel & Consonant Counting | [strings.go](ds/strings.go) | `CountVowelsConsonants` |
| String Reversal | [strings.go](ds/strings.go) | `ReverseString` |
| String Palindrome | [strings.go](ds/strings.go) | `IsStringPalindrome` |
| Tokenization | [strings.go](ds/strings.go) | `Tokenize` |
| Merge Alternately | [strings.go](ds/strings.go) | `MergeAlternately` |

### Helpers — `ds/`

| Topic | File | Functions |
|-------|------|-----------|
| GCD (Euclidean) | [helpers.go](ds/helpers.go) | `FindGCD` |

### Algorithms — `algo/`

| Topic | File | Functions |
|-------|------|-----------|
| Bubble Sort | [sorting.go](algo/sorting.go) | `BubbleSort` |
| Insertion Sort | [sorting.go](algo/sorting.go) | `InsertionSort` |
| Selection Sort | [sorting.go](algo/sorting.go) | `SelectionSort` |
| Linear Search | [search.go](algo/search.go) | `LinearSearch` |
| Binary Search | [search.go](algo/search.go) | `BinarySearch` |
| Find Maximum | [search.go](algo/search.go) | `FindMax` |
| Bitwise Max (AND/OR/XOR) | [bitwise.go](algo/bitwise.go) | `CalculateMaximum` |

### Mathematical & Geometry Operations — `algo/`

| Topic | File | Functions |
|-------|------|-----------|
| Factorial | [math.go](algo/math.go) | `Factorial` |
| Sum of Natural Numbers | [math.go](algo/math.go) | `SumOfNaturalNumbers` |
| GCD | [math.go](algo/math.go) | `GCD` |
| Power (Binary Exponentiation) | [math.go](algo/math.go) | `Power` |
| Fibonacci | [math.go](algo/math.go) | `Fibonacci`, `FibonacciSeries`, `FibonacciMemoized` |
| Prime Checking | [math.go](algo/math.go) | `IsPrime` |
| Perfect Number | [math.go](algo/math.go) | `IsPerfectNumber` |
| Leap Year | [math.go](algo/math.go) | `IsLeapYear` |
| Armstrong Number | [math.go](algo/math.go) | `IsArmstrong` |
| Palindrome Number | [math.go](algo/math.go) | `IsPalindrome` |
| Reverse Number | [math.go](algo/math.go) | `ReverseNumber` |
| Find Factors | [math.go](algo/math.go) | `FindFactors` |
| Rectangle | [math.go](algo/math.go) | `NewRectangle`, `Area`, `Perimeter`, `SetLength`, `SetBreadth` |
| Complex Numbers | [math.go](algo/math.go) | `NewComplex`, `Add`, `Subtract`, `Multiply` |

---

## How to Run

```bash
# Run the demo
go run main.go

# Run all tests
go test ./...

# Run tests with verbose output
go test ./... -v

# Run tests for a specific package
go test ./ds -v
go test ./algo -v

# Run with coverage
go test ./... -cover

# Run benchmarks
go test ./... -bench=. -benchmem
```
