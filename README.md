# Go Playground - Algorithms and Data Structures

This repository contains a comprehensive collection of algorithms, data structures, and mathematical operations implemented in idiomatic, optimized Go with comprehensive unit tests.

## 📁 Project Structure

```
go/
├── algorithms/          # Algorithm implementations
│   ├── bitwise.go      # Bitwise operations
│   ├── search.go       # Linear and binary search
│   ├── sorting.go      # Bubble, insertion, selection sort
│   └── *_test.go       # Comprehensive tests
├── arrays/             # Array operations
│   ├── operations.go   # Reverse, rotate, merge, rearrange
│   └── operations_test.go
├── datastructures/     # Data structures
│   ├── linkedlist.go   # Singly linked list
│   ├── stack.go        # Array and linked list stack
│   └── *_test.go
├── geometry/           # Geometric types
│   ├── complex.go      # Complex number operations
│   ├── rectangle.go    # Rectangle with validation
│   └── *_test.go
├── math/               # Mathematical operations
│   ├── basic.go        # Factorial, GCD, Fibonacci, primes, etc.
│   └── basic_test.go
├── strings/            # String operations
│   ├── operations.go   # Reverse, palindrome, merge, tokenize
│   └── operations_test.go
├── lib/                # Legacy refactored utilities
│   ├── lib.go          # Optimized array/string utilities
│   └── lib_test.go
└── main.go             # Demo application
```

## 🚀 Features

### Data Structures
- **Linked List**: Create, display, traverse (recursive), count, sum
- **Array Stack**: Fixed-size stack with push, pop, peek operations
- **Linked List Stack**: Dynamic stack implementation

### Algorithms
- **Sorting**: Bubble sort (optimized), Insertion sort, Selection sort
- **Searching**: Linear search, Binary search, Find maximum
- **Bitwise**: Calculate maximum AND, OR, XOR operations

### Mathematical Operations
- Factorial calculation
- Sum of natural numbers
- Perfect number checker
- Leap year checker
- Prime number checker
- GCD (Euclidean algorithm)
- Power calculation (optimized)
- Fibonacci (iterative, memoized)
- Armstrong number checker
- Palindrome number checker
- Number reversal

### String Operations
- Case conversion
- Vowel/consonant counting
- String reversal
- Palindrome checking
- Tokenization
- Alternate merging

### Array Operations
- Reversal (in-place and with extra space)
- Rotation (clockwise)
- Rearrangement
- Merge sorted arrays
- Maximum average in sliding window

### Geometry
- **Rectangle**: Area, perimeter with validation
- **Complex Numbers**: Addition, subtraction, multiplication

## 🎯 Optimizations

### Performance Improvements
1. **String Operations**: Using `strings.Builder` instead of string concatenation
2. **Array Operations**: In-place algorithms where possible to reduce memory
3. **Sorting**: Early termination in bubble sort when array is sorted
4. **Search**: Optimized binary search with overflow-safe midpoint calculation
5. **Math**: Iterative Fibonacci instead of naive recursion, memoization support
6. **Prime Checking**: Optimized with 6k±1 optimization
7. **GCD**: Euclidean algorithm with O(log n) complexity

### Memory Optimizations
- Preallocated slices with `make()` where size is known
- In-place operations to avoid extra allocations
- `strings.Builder.Grow()` for known string sizes

### Code Quality
- Idiomatic Go patterns
- Proper error handling
- Exported functions with documentation
- Consistent naming conventions
- Time/space complexity documented

## 🧪 Testing

### Run All Tests
```bash
cd go
go test ./...
```

### Run Tests with Coverage
```bash
go test ./... -cover
```

### Run Specific Package Tests
```bash
go test ./algorithms -v
go test ./datastructures -v
go test ./math -v
```

### Run Benchmarks
```bash
go test ./... -bench=. -benchmem
```

## 📊 Test Coverage

All packages have comprehensive unit tests covering:
- ✅ Normal cases
- ✅ Edge cases (empty, single element)
- ✅ Boundary conditions
- ✅ Error conditions
- ✅ Performance benchmarks

**Test Statistics:**
- Total test functions: 100+
- All tests passing ✓
- Benchmarks included for performance-critical functions

## 🏃 Running the Demo

```bash
cd go
go run main.go
```

This demonstrates all implemented functionality including:
- Linked list operations
- Stack operations (array and linked list)
- Sorting algorithms
- Search algorithms
- Mathematical operations
- String manipulations
- Array operations
- Geometry calculations
- Bitwise operations

## � Implementation Features

1. **Memory Management**: No manual memory management; Go's garbage collector handles it
2. **Error Handling**: Using Go's idiomatic error return pattern instead of error codes
3. **Null Safety**: Using nil checks and proper initialization
4. **Slices**: Dynamic arrays using Go slices instead of manual pointer arithmetic
5. **Interfaces**: Go's implicit interfaces instead of C++ virtual functions
6. **Methods**: Receiver methods instead of class member functions
7. **Packages**: Organized into logical packages with proper encapsulation

## 📈 Performance Characteristics

| Operation | Time Complexity | Space Complexity |
|-----------|----------------|------------------|
| Bubble Sort | O(n²) | O(1) |
| Insertion Sort | O(n²) | O(1) |
| Selection Sort | O(n²) | O(1) |
| Binary Search | O(log n) | O(1) |
| Linear Search | O(n) | O(1) |
| GCD | O(log min(a,b)) | O(1) |
| Fibonacci (iterative) | O(n) | O(1) |
| Fibonacci (memoized) | O(n) | O(n) |
| Prime Check | O(√n) | O(1) |

## 🛠️ Requirements

- Go 1.19 or higher
- No external dependencies (uses only standard library)

## 📚 Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## ✅ Completed Tasks

- ✓ Implemented comprehensive algorithms and data structures
- ✓ Refactored code for maximum optimization
- ✓ Implemented comprehensive unit tests (100+ test cases)
- ✓ Added benchmark tests for performance-critical functions
- ✓ Organized code into logical packages
- ✓ Added proper documentation and comments
- ✓ All tests passing
- ✓ Demo application working

## 🎓 Learning Outcomes

This project demonstrates:
- Idiomatic Go programming patterns
- Efficient algorithm implementations
- Proper package organization
- Comprehensive testing strategies
- Performance optimization techniques
- Clean code principles
