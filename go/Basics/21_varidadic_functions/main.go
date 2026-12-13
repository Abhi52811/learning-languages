package main

import "fmt"

func main() {
	// ---- basic variadic: zero or more trailing arguments collected into a slice ----
	fmt.Println("---- basic variadic ----")
	fmt.Println(sum())
	fmt.Println(sum(1))
	fmt.Println(sum(1, 2, 3, 4))

	// ---- spreading an existing slice with ... ----
	// without the "...", passing a []int directly to sum(nums...int) is a compile error
	fmt.Println("---- spreading a slice ----")
	nums := []int{5, 10, 15}
	fmt.Println(sum(nums...))

	// ---- mixing fixed parameters with a trailing variadic one ----
	// the variadic parameter MUST be last - Go only allows one, and only at the end
	fmt.Println("---- fixed + variadic ----")
	fmt.Println(joinWithPrefix("item:", "a", "b", "c"))

	// ---- inside the function, a variadic param behaves exactly like a slice ----
	// you can range over it, index it, check its len, even pass it to another variadic call
	fmt.Println("---- variadic behaves like a slice internally ----")
	fmt.Println(first3(10, 20, 30, 40, 50))

	// ---- nil / empty variadic: calling with zero args gives a nil slice, NOT a crash ----
	fmt.Println("---- empty variadic is a nil slice ----")
	describeSlice()
	describeSlice(1, 2)

	// ---- real-world example: fmt.Println/Printf themselves are variadic ----
	// their signature is func Println(a ...interface{}) (n int, err error)
	// "...interface{}" (or "...any" in modern Go) is how they accept ANY mix of types/counts
	fmt.Println("---- variadic with interface{} (any type, any count) ----")
	logValues("id", 42, true, 3.14, "done")

	// ---- building your own min/max style variadic helper ----
	fmt.Println("---- custom variadic min/max ----")
	fmt.Println("max:", maxOf(3, 7, 2, 9, 4))
	fmt.Println("min:", minOf(3, 7, 2, 9, 4))

	// ---- append() is itself a variadic builtin - this is why append(s, a, b, c) works ----
	fmt.Println("---- append is variadic too ----")
	grown := append([]int{1}, 2, 3, 4) // append(slice, elems ...int)
	fmt.Println(grown)
	// and that's also why append(s1, s2...) is the idiom for concatenating two slices
	s1 := []int{1, 2}
	s2 := []int{3, 4}
	fmt.Println(append(s1, s2...))

	// ---- gotcha: a variadic slice passed through "..." is NOT copied - it's shared ----
	// mutating elements inside the function affects the caller's original slice
	fmt.Println("---- variadic param shares the underlying array when spread ----")
	original := []int{1, 2, 3}
	zeroOutFirst(original...)
	fmt.Println("original after call:", original) // first element is now 0
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// prefix is a normal fixed parameter, items is the trailing variadic one
func joinWithPrefix(prefix string, items ...string) string {
	result := prefix
	for _, item := range items {
		result += " " + item
	}
	return result
}

func first3(nums ...int) []int {
	if len(nums) <= 3 {
		return nums
	}
	return nums[:3] // slicing works exactly like on any other slice
}

func describeSlice(nums ...int) {
	fmt.Println("nums == nil:", nums == nil, "len:", len(nums))
}

// interface{} (or "any") lets a variadic function accept mixed types in one call
func logValues(values ...interface{}) {
	for _, v := range values {
		fmt.Printf("%v (%T)\n", v, v)
	}
}

func maxOf(nums ...int) int {
	max := nums[0]
	for _, n := range nums[1:] {
		if n > max {
			max = n
		}
	}
	return max
}

func minOf(nums ...int) int {
	min := nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
	}
	return min
}

func zeroOutFirst(nums ...int) {
	if len(nums) > 0 {
		nums[0] = 0 // mutates the caller's original array when called as zeroOutFirst(original...)
	}
}
