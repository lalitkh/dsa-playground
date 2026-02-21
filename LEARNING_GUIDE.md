# Go Playground — Comprehensive Learning Guide

A structured, topic-by-topic walkthrough of every algorithm, data structure, and technique implemented in this codebase. Each section explains the **concept**, links to the **source code**, highlights the **key lines**, and provides **complexity analysis**.

---

## Table of Contents

1. [Data Structures](#1-data-structures)
   - 1.1 [Singly Linked List](#11-singly-linked-list)
   - 1.2 [Array Stack (Fixed-Size)](#12-array-stack-fixed-size)
   - 1.3 [Linked List Stack (Dynamic)](#13-linked-list-stack-dynamic)
2. [Sorting Algorithms](#2-sorting-algorithms)
   - 2.1 [Bubble Sort](#21-bubble-sort)
   - 2.2 [Insertion Sort](#22-insertion-sort)
   - 2.3 [Selection Sort](#23-selection-sort)
3. [Searching Algorithms](#3-searching-algorithms)
   - 3.1 [Linear Search](#31-linear-search)
   - 3.2 [Binary Search](#32-binary-search)
   - 3.3 [Find Maximum](#33-find-maximum)
4. [Mathematical Operations](#4-mathematical-operations)
   - 4.1 [Factorial](#41-factorial)
   - 4.2 [Sum of Natural Numbers (Gauss Formula)](#42-sum-of-natural-numbers)
   - 4.3 [GCD (Euclidean Algorithm)](#43-gcd-euclidean-algorithm)
   - 4.4 [Power (Binary Exponentiation)](#44-power-binary-exponentiation)
   - 4.5 [Fibonacci (Iterative, Memoized, Series)](#45-fibonacci)
   - 4.6 [Prime Checking (6k±1 Optimization)](#46-prime-checking)
   - 4.7 [Perfect Number](#47-perfect-number)
   - 4.8 [Leap Year](#48-leap-year)
   - 4.9 [Armstrong Number](#49-armstrong-number)
   - 4.10 [Palindrome Number](#410-palindrome-number)
   - 4.11 [Reverse Number](#411-reverse-number)
   - 4.12 [Find Factors](#412-find-factors)
5. [String Operations](#5-string-operations)
   - 5.1 [Uppercase Conversion](#51-uppercase-conversion)
   - 5.2 [Vowel & Consonant Counting](#52-vowel--consonant-counting)
   - 5.3 [String Reversal](#53-string-reversal)
   - 5.4 [String Palindrome](#54-string-palindrome)
   - 5.5 [Tokenization](#55-tokenization)
   - 5.6 [Merge Alternately](#56-merge-alternately)
6. [Array Operations](#6-array-operations)
   - 6.1 [Rearrange Array](#61-rearrange-array)
   - 6.2 [Rotate Clockwise](#62-rotate-clockwise)
   - 6.3 [Reverse Array](#63-reverse-array)
   - 6.4 [Merge Sorted Arrays](#64-merge-sorted-arrays)
   - 6.5 [Sliding Window — Max Average](#65-sliding-window--max-average)
7. [Geometry & Complex Numbers](#7-geometry--complex-numbers)
   - 7.1 [Rectangle](#71-rectangle)
   - 7.2 [Complex Number Arithmetic](#72-complex-number-arithmetic)
8. [Bitwise Operations](#8-bitwise-operations)
   - 8.1 [Calculate Maximum AND / OR / XOR](#81-calculate-maximum-and--or--xor)
9. [Go Patterns & Idioms Used](#9-go-patterns--idioms-used)
10. [Complexity Reference Table](#10-complexity-reference-table)
11. [How to Run & Test](#11-how-to-run--test)

---

## 1. Data Structures

### 1.1 Singly Linked List

> **Source:** [`datastructures/linkedlist.go`](datastructures/linkedlist.go)

A linked list is a linear data structure where each element (node) contains a value and a pointer to the next node. Unlike arrays, linked lists do not store elements contiguously in memory, which makes insertions and deletions O(1) at known positions but random access O(n).

```
Head → [9 | •] → [7 | •] → [1 | •] → [3 | nil]
```

#### Key Functions

| Function | What it does | Complexity |
|---|---|---|
| [`NewLinkedList(arr)`](datastructures/linkedlist.go) | Builds a list from a slice, linking nodes tail-to-head | O(n) |
| [`Display()`](datastructures/linkedlist.go) | Iterative traversal printing each node | O(n) |
| [`RecursiveDisplay()`](datastructures/linkedlist.go) | Prints head-to-tail using **process-then-recurse** | O(n) |
| [`RecursiveReverseDisplay()`](datastructures/linkedlist.go) | Prints tail-to-head using **recurse-then-process** | O(n) |
| [`Count()`](datastructures/linkedlist.go) | Counts nodes via iterative traversal | O(n) |
| [`Sum()`](datastructures/linkedlist.go) | Sums all node values | O(n) |

#### Learning Points
- **Pointer-based structures** — Go uses `*Node` pointers; garbage collection frees unreachable nodes automatically.
- **Recursion patterns** — `RecursiveDisplay` vs `RecursiveReverseDisplay` differ only in whether the print happens *before* or *after* the recursive call. This is a fundamental recursion concept.
- **Nil as sentinel** — `nil` marks the end of the list, replacing C's `NULL`.

---

### 1.2 Array Stack (Fixed-Size)

> **Source:** [`datastructures/stack.go`](datastructures/stack.go) — `ArrayStack` section

A stack is a **LIFO** (Last-In, First-Out) data structure. The array-based version uses a pre-allocated slice and a `top` index.

```
Index:  0   1   2   3   4   5
Data: [ 6 | 8 | 9 | 10| _ | _ ]
                  top ──^
```

#### Key Functions

| Function | What it does | Complexity |
|---|---|---|
| [`NewArrayStack(size)`](datastructures/stack.go) | Creates stack with fixed capacity | O(1) |
| [`Push(x)`](datastructures/stack.go) | Increments `top`, places element | O(1) |
| [`Pop()`](datastructures/stack.go) | Reads top element, decrements `top` | O(1) |
| [`Peek(pos)`](datastructures/stack.go) | Returns element at 1-based position from top | O(1) |
| [`ToSlice()`](datastructures/stack.go) | Converts to slice (top → bottom order) | O(n) |

#### Learning Points
- **Error handling** — Go returns `(value, error)` tuples instead of using exceptions or sentinel values like C's `-1`.
- **Fixed capacity** — `Push` returns an error when full, unlike dynamic structures.
- **Peek indexing** — Position 1 = top element. Internally: `index = top - pos + 1`.

---

### 1.3 Linked List Stack (Dynamic)

> **Source:** [`datastructures/stack.go`](datastructures/stack.go) — `LinkedListStack` section

Same LIFO semantics as ArrayStack but backed by a singly linked list. No capacity limit — grows dynamically.

```
top → [10] → [4] → [8] → [6] → nil
```

#### Learning Points
- **Push** creates a new node pointing to the old top, then updates `top`. One allocation, O(1).
- **Pop** reads `top.Data`, advances `top` to `top.Next`. The old node becomes eligible for garbage collection.
- **Trade-off vs ArrayStack** — no capacity limit, but each element has pointer overhead (~8 bytes on 64-bit).

---

## 2. Sorting Algorithms

> **Source:** [`algorithms/sorting.go`](algorithms/sorting.go)

All three sorts operate **in-place** (O(1) extra space) and sort in **ascending order**.

### 2.1 Bubble Sort

Repeatedly walks through the array comparing adjacent pairs and swapping them if out of order. After each full pass, the largest unsorted element "bubbles" to its correct position.

```
Pass 1: [8,3,5,2] → compare 8>3 swap → [3,8,5,2] → 8>5 swap → [3,5,8,2] → 8>2 swap → [3,5,2,8]
Pass 2: [3,5,2,8] → 3<5 ok → 5>2 swap → [3,2,5,8]
Pass 3: [3,2,5,8] → 3>2 swap → [2,3,5,8] ✓
```

**Optimization:** A `swapped` flag exits early if a full pass makes no swaps (array is sorted).

| Case | Time |
|---|---|
| Best (already sorted) | O(n) |
| Average / Worst | O(n²) |

**Stability:** Stable — equal elements keep their relative order.

---

### 2.2 Insertion Sort

Builds the sorted portion one element at a time. Each new element is "inserted" into its correct position by shifting larger elements to the right.

```
[8, |3, 5, 2]  key=3 → shift 8 → [3, 8, |5, 2]
[3, 8, |5, 2]  key=5 → shift 8 → [3, 5, 8, |2]
[3, 5, 8, |2]  key=2 → shift 8,5,3 → [2, 3, 5, 8] ✓
```

Best for **small or nearly-sorted** datasets. Used as the base case in many hybrid sorts (e.g., Timsort).

| Case | Time |
|---|---|
| Best (already sorted) | O(n) |
| Average / Worst | O(n²) |

**Stability:** Stable.

---

### 2.3 Selection Sort

Finds the minimum element in the unsorted portion and swaps it into the next sorted position.

```
[8, 3, 5, 2]  min=2 at idx 3 → swap with idx 0 → [2, 3, 5, 8]
[2, |3, 5, 8]  min=3 at idx 1 → already in place
...
```

Always O(n²) regardless of input order — it must scan the entire unsorted portion each time.

**Stability:** Not stable (the swap can change relative order of equal elements).

---

## 3. Searching Algorithms

> **Source:** [`algorithms/search.go`](algorithms/search.go)

### 3.1 Linear Search

Scans every element from left to right. Works on **any** array (sorted or unsorted).

```go
// Returns (index, true) on match, (-1, false) otherwise.
func LinearSearch(arr []int, key int) (int, bool)
```

**When to use:** Small datasets or unsorted data.

| Time | Space |
|---|---|
| O(n) | O(1) |

---

### 3.2 Binary Search

Divides the search space in half each iteration. **Requires sorted input.**

```
arr = [1, 3, 5, 7, 9, 11, 13]   key = 7
       low           mid              high
Step 1: mid=7 → found!
```

**Key detail:** Midpoint is calculated as `low + (high-low)/2` instead of `(low+high)/2` to prevent **integer overflow** when `low` and `high` are very large.

| Time | Space |
|---|---|
| O(log n) | O(1) |

---

### 3.3 Find Maximum

Single-pass scan tracking the largest value seen so far.

| Time | Space |
|---|---|
| O(n) | O(1) |

---

## 4. Mathematical Operations

> **Source:** [`math/basic.go`](math/basic.go)

### 4.1 Factorial

Computes `n! = 1 × 2 × … × n` iteratively. Uses `uint64` to handle large values (up to 20! = 2,432,902,008,176,640,000).

```go
func Factorial(n int) uint64
```

**Why iterative?** Avoids O(n) call-stack depth that recursion would require.

---

### 4.2 Sum of Natural Numbers

Uses the **Gauss formula** `S = n(n+1)/2` for O(1) computation instead of looping.

**Story:** Young Gauss reportedly computed 1+2+…+100 = 5050 in seconds using this trick.

---

### 4.3 GCD (Euclidean Algorithm)

Repeatedly replaces `(a, b)` with `(b, a%b)` until `b == 0`.

```
GCD(54, 24) → GCD(24, 6) → GCD(6, 0) → 6
```

```go
func GCD(a, b int) int
```

| Time | Space |
|---|---|
| O(log min(a,b)) | O(1) |

---

### 4.4 Power (Binary Exponentiation)

Computes `base^exp` in O(log exp) multiplications instead of O(exp).

**Algorithm:** If exp is odd, multiply result by base. Then square base and halve exp.

```
2^10: result=1
  exp=10 (even) → base=4, exp=5
  exp=5  (odd)  → result=4, base=16, exp=2
  exp=2  (even) → base=256, exp=1
  exp=1  (odd)  → result=1024
```

---

### 4.5 Fibonacci

Three implementations demonstrating different approaches:

| Function | Approach | Time | Space |
|---|---|---|---|
| [`Fibonacci(n)`](math/basic.go) | Iterative (two variables) | O(n) | O(1) |
| [`FibonacciSeries(n)`](math/basic.go) | Iterative (builds full slice) | O(n) | O(n) |
| [`FibonacciMemoized(n)`](math/basic.go) | Top-down recursion + cache | O(n) | O(n) |

**Key insight:** Naive recursion is O(2^n) because it recomputes sub-problems. Memoization caches results so each sub-problem is solved only once — a core **dynamic programming** technique.

```
Naive:     fib(5) calls fib(4)+fib(3), fib(4) calls fib(3)+fib(2) ... (exponential)
Memoized:  fib(5) → fib(4) → fib(3) → fib(2) → fib(1) (linear, each computed once)
```

---

### 4.6 Prime Checking

Uses the **6k±1 optimization**: all primes > 3 are of the form `6k-1` or `6k+1`. After eliminating multiples of 2 and 3, only test divisors of that form.

```go
for i := 5; i*i <= n; i += 6 {
    if n%i == 0 || n%(i+2) == 0 { return false }
}
```

This reduces the number of trial divisions by ~3× compared to checking every odd number.

| Time | Space |
|---|---|
| O(√n) | O(1) |

---

### 4.7 Perfect Number

A number equals the sum of its proper divisors. Optimized by iterating only to √n.

Examples: **6** (1+2+3), **28** (1+2+4+7+14), **496**.

---

### 4.8 Leap Year

Implements the Gregorian calendar rules in priority order:

1. Divisible by 400 → **leap** (e.g., 2000)
2. Divisible by 100 → **not leap** (e.g., 1900)
3. Divisible by 4 → **leap** (e.g., 2024)
4. Otherwise → **not leap**

---

### 4.9 Armstrong Number

A 3-digit number where the sum of cubes of its digits equals the number itself.

```
153 = 1³ + 5³ + 3³ = 1 + 125 + 27 = 153 ✓
```

---

### 4.10 Palindrome Number

A number that reads the same forwards and backwards (e.g., 121, 12321). Implemented by reversing the digits and comparing.

---

### 4.11 Reverse Number

Extracts digits from right to left using `%10` and builds the reversed number using `*10 +`.

```
12345 → rev = 0*10+5=5 → 5*10+4=54 → 54*10+3=543 → 543*10+2=5432 → 5432*10+1=54321
```

---

### 4.12 Find Factors

Returns all proper divisors by iterating only to √n and collecting both the small divisor `i` and its complement `n/i`.

---

## 5. String Operations

> **Source:** [`strings/operations.go`](strings/operations.go)

### 5.1 Uppercase Conversion

Delegates to Go's `strings.ToUpper()` which handles full Unicode.

---

### 5.2 Vowel & Consonant Counting

Iterates over runes, normalizes to lowercase, and classifies each letter.

**Go idiom:** `for _, ch := range s` iterates over Unicode code points (runes), not bytes.

---

### 5.3 String Reversal

Converts to `[]rune` first to correctly handle multi-byte Unicode characters, then uses the **two-pointer swap** technique.

```go
runes := []rune(s)
for i := 0; i < n/2; i++ {
    runes[i], runes[n-1-i] = runes[n-1-i], runes[i]
}
```

**Why runes?** A byte-level reversal would break multi-byte characters (e.g., emoji, CJK).

---

### 5.4 String Palindrome

Same two-pointer approach as reversal, but returns `false` on the first mismatch instead of swapping.

---

### 5.5 Tokenization

Wraps `strings.Split()` — splits a string by a delimiter into a slice of substrings.

---

### 5.6 Merge Alternately

Interleaves two strings character by character. Uses `strings.Builder` for efficient concatenation.

**Why Builder?** String concatenation with `+=` creates a new string each time (O(n²) total). `Builder` appends to an internal buffer (amortized O(1) per write).

---

## 6. Array Operations

> **Source:** [`arrays/operations.go`](arrays/operations.go)

### 6.1 Rearrange Array

Places each value `v` at index `v` (if `0 ≤ v < n`), filling gaps with `-1`.

Two versions:
- **`RearrangeArray`** — creates a new slice, O(n) time + O(n) space.
- **`RearrangeArrayInPlace`** — swaps elements to their home indices, O(n) time + O(1) space.

---

### 6.2 Rotate Clockwise

Shifts all elements one position to the right; the last element wraps to index 0.

Two versions:
- **`RotateClockwise`** — returns a new slice using `copy()`.
- **`RotateClockwiseInPlace`** — saves last, shifts right, places saved at front.

---

### 6.3 Reverse Array

Two versions demonstrating the **space trade-off**:
- **`Reverse`** — new slice, O(n) space.
- **`ReverseInPlace`** — two-pointer swap, O(1) space.

---

### 6.4 Merge Sorted Arrays

Merges sorted slice `b` into sorted slice `a` (which has trailing zero-placeholders).

**Key technique:** Three pointers fill `a` from **right to left**, picking the larger element each time. This prevents overwriting unread elements.

```
a = [1, 3, 5, 0, 0, 0]   b = [2, 4, 6]
                  ↑ k              ↑ j
         ↑ i

Step 1: a[i]=5 < b[j]=6 → a[k]=6, j--, k--
Step 2: a[i]=5 > b[j]=4 → a[k]=5, i--, k--
...
Result: [1, 2, 3, 4, 5, 6]
```

| Time | Space |
|---|---|
| O(m + n) | O(1) |

---

### 6.5 Sliding Window — Max Average

Finds the maximum average of any contiguous subarray of length `k`.

**Sliding Window technique:**
1. Compute the sum of the first `k` elements.
2. Slide the window: subtract the element leaving, add the element entering.
3. Track the maximum sum.

```
arr = [1, 12, -5, -6, 50, 3]   k = 4

Window 1: [1, 12, -5, -6]  sum = 2
Window 2: [12, -5, -6, 50] sum = 51  ← max
Window 3: [-5, -6, 50, 3]  sum = 42

Max average = 51 / 4 = 12.75
```

This is O(n) instead of the brute-force O(n×k).

---

## 7. Geometry & Complex Numbers

### 7.1 Rectangle

> **Source:** [`geometry/rectangle.go`](geometry/rectangle.go)

Demonstrates the **constructor pattern** in Go — `NewRectangle` validates inputs and returns `(*Rectangle, error)`, enforcing that dimensions are always positive.

| Method | Formula |
|---|---|
| `Area()` | l × b |
| `Perimeter()` | 2 × (l + b) |

**Go pattern:** Setter methods (`SetLength`, `SetBreadth`) return `error` to maintain the invariant.

---

### 7.2 Complex Number Arithmetic

> **Source:** [`geometry/complex.go`](geometry/complex.go)

Implements addition, subtraction, and multiplication for complex numbers `(a + bi)`.

**Multiplication derivation (FOIL method):**
```
(a + bi)(c + di) = ac + adi + bci + bdi²
                 = ac + (ad + bc)i - bd       [since i² = -1]
                 = (ac - bd) + (ad + bc)i
```

**Go pattern:** Methods use **value receivers** (`func (c Complex)`) because `Complex` is a small struct that should be passed by value.

---

## 8. Bitwise Operations

### 8.1 Calculate Maximum AND / OR / XOR

> **Source:** [`algorithms/bitwise.go`](algorithms/bitwise.go)

Evaluates all pairs `(i, j)` where `1 ≤ i < j ≤ n` and finds the maximum result for each bitwise operation that is strictly less than `k`.

**Bitwise refresher:**

| Operator | Symbol | Rule | Example |
|---|---|---|---|
| AND | `&` | 1 only if both bits are 1 | `5 & 3 = 101 & 011 = 001 = 1` |
| OR | `\|` | 1 if either bit is 1 | `5 \| 3 = 101 \| 011 = 111 = 7` |
| XOR | `^` | 1 if bits differ | `5 ^ 3 = 101 ^ 011 = 110 = 6` |

---

## 9. Go Patterns & Idioms Used

This codebase demonstrates several important Go patterns:

### Multiple Return Values for Error Handling
```go
val, err := stack.Pop()
if err != nil {
    // handle error
}
```
Go uses `(value, error)` tuples instead of exceptions. This makes error paths explicit.

### Constructor Functions
```go
func NewRectangle(l, b float64) (*Rectangle, error)
func NewLinkedList(arr []int) *LinkedList
```
Go has no constructors. By convention, `NewTypeName` functions serve this role and can enforce invariants.

### Value vs Pointer Receivers
- **Value receiver** `func (c Complex) Add(...)` — used for small, immutable types.
- **Pointer receiver** `func (r *Rectangle) SetLength(...)` — used when the method modifies the receiver.

### Named Return Values
```go
func CountVowelsConsonants(s string) (vowels, consonants int)
```
Named returns serve as documentation and allow bare `return` statements.

### strings.Builder for Efficient Concatenation
```go
var result strings.Builder
result.WriteByte(ch)
return result.String()
```
Avoids O(n²) cost of repeated `+=` string concatenation.

### Table-Driven Tests
```go
tests := []struct {
    name     string
    input    int
    expected int
}{
    {"case 1", 5, 120},
    {"case 2", 0, 1},
}
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) { ... })
}
```
The standard Go testing pattern — clean, extensible, and produces clear output.

### Slice Pre-allocation
```go
result := make([]int, n)  // Pre-allocate known size
```
Avoids repeated `append` reallocations when the final size is known.

---

## 10. Complexity Reference Table

| Function | Time | Space | File |
|---|---|---|---|
| `NewLinkedList` | O(n) | O(n) | `datastructures/linkedlist.go` |
| `LinkedList.Count` | O(n) | O(1) | `datastructures/linkedlist.go` |
| `LinkedList.Sum` | O(n) | O(1) | `datastructures/linkedlist.go` |
| `ArrayStack.Push/Pop` | O(1) | O(1) | `datastructures/stack.go` |
| `ArrayStack.Peek` | O(1) | O(1) | `datastructures/stack.go` |
| `LinkedListStack.Push/Pop` | O(1) | O(1) | `datastructures/stack.go` |
| `BubbleSort` | O(n²) / O(n) best | O(1) | `algorithms/sorting.go` |
| `InsertionSort` | O(n²) / O(n) best | O(1) | `algorithms/sorting.go` |
| `SelectionSort` | O(n²) | O(1) | `algorithms/sorting.go` |
| `LinearSearch` | O(n) | O(1) | `algorithms/search.go` |
| `BinarySearch` | O(log n) | O(1) | `algorithms/search.go` |
| `FindMax` | O(n) | O(1) | `algorithms/search.go` |
| `Factorial` | O(n) | O(1) | `math/basic.go` |
| `SumOfNaturalNumbers` | O(1) | O(1) | `math/basic.go` |
| `IsPerfectNumber` | O(√n) | O(1) | `math/basic.go` |
| `IsPrime` | O(√n) | O(1) | `math/basic.go` |
| `GCD` | O(log min(a,b)) | O(1) | `math/basic.go` |
| `Power` | O(log exp) | O(1) | `math/basic.go` |
| `Fibonacci` | O(n) | O(1) | `math/basic.go` |
| `FibonacciMemoized` | O(n) | O(n) | `math/basic.go` |
| `ReverseString` | O(n) | O(n) | `strings/operations.go` |
| `MergeAlternately` | O(n+m) | O(n+m) | `strings/operations.go` |
| `RearrangeArray` | O(n) | O(n) | `arrays/operations.go` |
| `RearrangeArrayInPlace` | O(n) | O(1) | `arrays/operations.go` |
| `ReverseInPlace` | O(n) | O(1) | `arrays/operations.go` |
| `MergeSortedArrays` | O(m+n) | O(1) | `arrays/operations.go` |
| `FindMaxAverage` | O(n) | O(1) | `arrays/operations.go` |
| `CalculateMaximum` | O(n²) | O(1) | `algorithms/bitwise.go` |
| `Rectangle.Area` | O(1) | O(1) | `geometry/rectangle.go` |
| `Complex.Multiply` | O(1) | O(1) | `geometry/complex.go` |

---

## 11. How to Run & Test

### Run the demo application
```bash
cd go
go run main.go
```

### Run all tests
```bash
go test ./...
```

### Run tests with verbose output
```bash
go test ./... -v
```

### Run tests for a specific package
```bash
go test ./algorithms -v
go test ./datastructures -v
go test ./math -v
go test ./strings -v
go test ./arrays -v
go test ./geometry -v
go test ./lib -v
```

### Run tests with coverage report
```bash
go test ./... -cover
```

### Run benchmarks
```bash
go test ./... -bench=. -benchmem
```

### Run benchmarks for a specific package
```bash
go test ./algorithms -bench=. -benchmem
```

---

## Suggested Learning Path

If you are new to algorithms and data structures, work through the topics in this order:

1. **Start with arrays** — `arrays/operations.go` (Reverse, Rotate) to understand slice manipulation.
2. **Learn searching** — `algorithms/search.go` (Linear → Binary) to see the power of sorted data.
3. **Study sorting** — `algorithms/sorting.go` (Bubble → Insertion → Selection) to compare approaches.
4. **Explore math** — `math/basic.go` (Factorial, GCD, Fibonacci) for classic algorithmic thinking.
5. **Understand data structures** — `datastructures/linkedlist.go` then `datastructures/stack.go` for pointer-based structures.
6. **Practice strings** — `strings/operations.go` for Unicode-aware string processing.
7. **Advanced topics** — Sliding window (`FindMaxAverage`), merge sorted arrays, bitwise operations.

For each topic, read the source code comments, study the test cases in the corresponding `_test.go` file, and try modifying the code to deepen understanding.

---

*Happy coding!*
