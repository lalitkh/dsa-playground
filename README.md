# DSA Playground

A collection of Data Structures and Algorithms implemented in Go — converted from C/C++.

## Project Structure

```
dsa-playground/
├── main.go          # Demo driver
├── algo/            # Algorithms (sorting, searching, math, bitwise, geometry)
└── ds/              # Data Structures (linked list, stack, queue, arrays, strings)
```

## Table of Contents

### Data Structures (`ds/`)

#### Linked List — `linkedlist.go`

| Type | Definition |
|---|---|
| `Node` | `struct { Data int; Next *Node }` |
| `LinkedList` | `struct { Head *Node }` |

| Function / Method | Signature |
|---|---|
| `NewLinkedList` | `func NewLinkedList(arr []int) *LinkedList` |
| `Display` | `func (ll *LinkedList) Display()` |
| `RecursiveDisplay` | `func (ll *LinkedList) RecursiveDisplay()` |
| `RecursiveReverseDisplay` | `func (ll *LinkedList) RecursiveReverseDisplay()` |
| `Count` | `func (ll *LinkedList) Count() int` |
| `Sum` | `func (ll *LinkedList) Sum() int` |

#### Stack — `stack.go`

| Type | Definition |
|---|---|
| `ArrayStack` | `struct { data []int; top int; size int }` |
| `StackNode` | `struct { Data int; Next *StackNode }` |
| `LinkedListStack` | `struct { top *StackNode }` |

| Function / Method | Signature |
|---|---|
| `NewArrayStack` | `func NewArrayStack(size int) *ArrayStack` |
| `Push` *(ArrayStack)* | `func (s *ArrayStack) Push(x int) error` |
| `Pop` *(ArrayStack)* | `func (s *ArrayStack) Pop() (int, error)` |
| `Peek` *(ArrayStack)* | `func (s *ArrayStack) Peek(pos int) (int, error)` |
| `IsEmpty` *(ArrayStack)* | `func (s *ArrayStack) IsEmpty() bool` |
| `IsFull` *(ArrayStack)* | `func (s *ArrayStack) IsFull() bool` |
| `Size` *(ArrayStack)* | `func (s *ArrayStack) Size() int` |
| `ToSlice` *(ArrayStack)* | `func (s *ArrayStack) ToSlice() []int` |
| `NewLinkedListStack` | `func NewLinkedListStack() *LinkedListStack` |
| `Push` *(LinkedListStack)* | `func (s *LinkedListStack) Push(x int)` |
| `Pop` *(LinkedListStack)* | `func (s *LinkedListStack) Pop() (int, error)` |
| `Peek` *(LinkedListStack)* | `func (s *LinkedListStack) Peek() (int, error)` |
| `IsEmpty` *(LinkedListStack)* | `func (s *LinkedListStack) IsEmpty() bool` |
| `ToSlice` *(LinkedListStack)* | `func (s *LinkedListStack) ToSlice() []int` |

#### Queue — `queue.go`

| Type | Definition |
|---|---|
| `ArrayQueue` | `struct { data []int; front int; rear int; count int; size int }` |
| `QueueNode` | `struct { Data int; Next *QueueNode }` |
| `LinkedListQueue` | `struct { front *QueueNode; rear *QueueNode }` |

| Function / Method | Signature |
|---|---|
| `NewArrayQueue` | `func NewArrayQueue(size int) *ArrayQueue` |
| `Enqueue` *(ArrayQueue)* | `func (q *ArrayQueue) Enqueue(x int) error` |
| `Dequeue` *(ArrayQueue)* | `func (q *ArrayQueue) Dequeue() (int, error)` |
| `Peek` *(ArrayQueue)* | `func (q *ArrayQueue) Peek() (int, error)` |
| `IsEmpty` *(ArrayQueue)* | `func (q *ArrayQueue) IsEmpty() bool` |
| `IsFull` *(ArrayQueue)* | `func (q *ArrayQueue) IsFull() bool` |
| `Size` *(ArrayQueue)* | `func (q *ArrayQueue) Size() int` |
| `ToSlice` *(ArrayQueue)* | `func (q *ArrayQueue) ToSlice() []int` |
| `NewLinkedListQueue` | `func NewLinkedListQueue() *LinkedListQueue` |
| `Enqueue` *(LinkedListQueue)* | `func (q *LinkedListQueue) Enqueue(x int)` |
| `Dequeue` *(LinkedListQueue)* | `func (q *LinkedListQueue) Dequeue() (int, error)` |
| `Peek` *(LinkedListQueue)* | `func (q *LinkedListQueue) Peek() (int, error)` |
| `IsEmpty` *(LinkedListQueue)* | `func (q *LinkedListQueue) IsEmpty() bool` |
| `ToSlice` *(LinkedListQueue)* | `func (q *LinkedListQueue) ToSlice() []int` |

#### Arrays — `arrays.go`

| Function | Signature |
|---|---|
| `Reverse` | `func Reverse(arr []int) []int` |
| `ReverseInPlace` | `func ReverseInPlace(arr []int)` |
| `RotateClockwise` | `func RotateClockwise(arr []int) []int` |
| `RotateClockwiseInPlace` | `func RotateClockwiseInPlace(arr []int)` |
| `RearrangeArray` | `func RearrangeArray(arr []int) []int` |
| `RearrangeArrayInPlace` | `func RearrangeArrayInPlace(arr []int)` |
| `FindMaxAverage` | `func FindMaxAverage(arr []int, k int) float64` |
| `MergeSortedArrays` | `func MergeSortedArrays(a []int, m int, b []int, n int)` |

#### Strings — `strings.go`

| Function | Signature |
|---|---|
| `ToUpperCase` | `func ToUpperCase(s string) string` |
| `ReverseString` | `func ReverseString(s string) string` |
| `CountVowelsConsonants` | `func CountVowelsConsonants(s string) (vowels, consonants int)` |
| `IsStringPalindrome` | `func IsStringPalindrome(s string) bool` |
| `Tokenize` | `func Tokenize(s, delimiter string) []string` |
| `MergeAlternately` | `func MergeAlternately(word1, word2 string) string` |

#### Helpers — `helpers.go`

| Function | Signature |
|---|---|
| `FindGCD` | `func FindGCD(a, b int) int` |

---

### Algorithms (`algo/`)

#### Sorting — `sorting.go`

| Function | Signature |
|---|---|
| `BubbleSort` | `func BubbleSort(arr []int)` |
| `InsertionSort` | `func InsertionSort(arr []int)` |
| `SelectionSort` | `func SelectionSort(arr []int)` |

#### Searching — `search.go`

| Function | Signature |
|---|---|
| `LinearSearch` | `func LinearSearch(arr []int, key int) (int, bool)` |
| `BinarySearch` | `func BinarySearch(arr []int, key int) (int, bool)` |
| `FindMax` | `func FindMax(arr []int) (int, error)` |

#### Math — `math.go`

| Function | Signature |
|---|---|
| `Factorial` | `func Factorial(n int) uint64` |
| `SumOfNaturalNumbers` | `func SumOfNaturalNumbers(n int) int` |
| `IsPerfectNumber` | `func IsPerfectNumber(n int) bool` |
| `IsLeapYear` | `func IsLeapYear(year int) bool` |
| `IsPrime` | `func IsPrime(n int) bool` |
| `FindFactors` | `func FindFactors(n int) []int` |
| `ReverseNumber` | `func ReverseNumber(n int) int` |
| `IsArmstrong` | `func IsArmstrong(n int) bool` |
| `IsPalindrome` | `func IsPalindrome(n int) bool` |
| `GCD` | `func GCD(a, b int) int` |
| `Power` | `func Power(base, exp int) int` |
| `Fibonacci` | `func Fibonacci(n int) int` |
| `FibonacciSeries` | `func FibonacciSeries(n int) []int` |
| `FibonacciMemoized` | `func FibonacciMemoized(n int) int` |

#### Geometry — `math.go`

| Type | Definition |
|---|---|
| `Rectangle` | `struct { Length float64; Breadth float64 }` |
| `Complex` | `struct { Real int; Img int }` |

| Function / Method | Signature |
|---|---|
| `NewRectangle` | `func NewRectangle(length, breadth float64) (*Rectangle, error)` |
| `Area` | `func (r *Rectangle) Area() float64` |
| `Perimeter` | `func (r *Rectangle) Perimeter() float64` |
| `SetLength` | `func (r *Rectangle) SetLength(length float64) error` |
| `SetBreadth` | `func (r *Rectangle) SetBreadth(breadth float64) error` |
| `NewComplex` | `func NewComplex(real, img int) Complex` |
| `Add` | `func (c Complex) Add(other Complex) Complex` |
| `Subtract` | `func (c Complex) Subtract(other Complex) Complex` |
| `Multiply` | `func (c Complex) Multiply(other Complex) Complex` |

#### Bitwise — `bitwise.go`

| Type | Definition |
|---|---|
| `BitwiseResult` | `struct { MaxAnd int; MaxOr int; MaxXor int }` |

| Function | Signature |
|---|---|
| `CalculateMaximum` | `func CalculateMaximum(n, k int) BitwiseResult` |

---

## Summary

| Category | Functions | Types | Methods |
|---|---|---|---|
| Sorting | 3 | 0 | 0 |
| Search | 3 | 0 | 0 |
| Math | 16 | 2 | 7 |
| Bitwise | 1 | 1 | 0 |
| Linked List | 1 | 2 | 5 |
| Stack | 2 | 3 | 12 |
| Queue | 2 | 3 | 12 |
| Arrays | 8 | 0 | 0 |
| Strings | 6 | 0 | 0 |
| Helpers | 1 | 0 | 0 |
| **Total** | **43** | **11** | **36** |

## Running

```bash
go run main.go
```

## Testing

```bash
go test ./...
```
