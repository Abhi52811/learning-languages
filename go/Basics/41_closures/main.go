package main

import "fmt"

// makeAdder returns a function that remembers base.
func makeAdder(base int) func(int) int {
	return func(x int) int { return base + x }
}

// apply calls f on every number and collects the results.
func apply(nums []int, f func(int) int) []int {
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		out = append(out, f(n))
	}
	return out
}

// memoizeFib returns a Fibonacci function that caches results in a closure-owned map.
func memoizeFib() func(int) int {
	cache := map[int]int{}
	var fib func(int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		if v, ok := cache[n]; ok {
			return v
		}
		v := fib(n-1) + fib(n-2)
		cache[n] = v
		return v
	}
	return fib
}

func main() {
	fmt.Println("---- closure keeps its own state ----")
	counter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()
	fmt.Println(counter(), counter(), counter())

	fmt.Println("---- function factory ----")
	add5 := makeAdder(5)
	fmt.Println(add5(1), add5(10))

	fmt.Println("---- passing a closure as an argument ----")
	fmt.Println(apply([]int{1, 2, 3}, func(n int) int { return n * n }))

	fmt.Println("---- memoized recursion ----")
	fib := memoizeFib()
	fmt.Println("fib(40) =", fib(40))
}
