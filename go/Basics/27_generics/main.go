package main

import "fmt"

// Number is a constraint: any type whose underlying type is one of these.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum works for any numeric type that satisfies Number.
func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// Map applies f to each element and returns a new slice of a different type.
func Map[T, U any](items []T, f func(T) U) []U {
	result := make([]U, 0, len(items))
	for _, item := range items {
		result = append(result, f(item))
	}
	return result
}

// Filter keeps only the elements for which keep returns true.
func Filter[T any](items []T, keep func(T) bool) []T {
	var result []T
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

// Pair is a generic struct with two type parameters.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) String() string {
	return fmt.Sprintf("%v=%v", p.Key, p.Value)
}

// Stack is a generic type with a method that uses its type parameter.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop returns the zero value and false when the stack is empty.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

// MyInt has underlying type int, so it satisfies Number through ~int.
type MyInt int

func main() {
	// Type inference: the compiler figures out T from the argument.
	fmt.Println("Sum ints:", Sum([]int{1, 2, 3}))
	fmt.Println("Sum floats:", Sum([]float64{1.5, 2.5}))
	fmt.Println("Sum MyInt:", Sum([]MyInt{4, 5}))

	// Explicit type argument when inference is not possible or you want to be clear.
	fmt.Println("Explicit:", Sum[int64]([]int64{10, 20}))

	words := []string{"go", "generics", "are", "fun"}
	lengths := Map(words, func(s string) int { return len(s) })
	fmt.Println("Lengths:", lengths)

	long := Filter(words, func(s string) bool { return len(s) > 2 })
	fmt.Println("Long words:", long)

	pair1 := Pair[string, int]{Key: "age", Value: 30}
	pair2 := Pair[string, int]{Key: "age", Value: 25}

	// You might want to compare keys:
	if pair1.Key == pair2.Key { // ← Requires comparable!
		fmt.Println("Same key")
	}
	fmt.Println("Pair1:", pair1)
	fmt.Println("Pair2:", pair2)

	var s Stack[string]
	s.Push("a")
	s.Push("b")
	top, ok := s.Pop()
	fmt.Println("Popped:", top, ok)

	var empty Stack[int]
	v, ok := empty.Pop()
	fmt.Println("Empty pop:", v, ok) // zero value of int is 0
}
