package main

import "fmt"

func main() {
	// ---- slice literal: looks like an array, but no size given ----
	// this is a slice, not an array - size is NOT part of its type
	fmt.Println("---- slice literal ----")
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println(fruits)

	// ---- what a slice actually is: a "view" over an underlying array ----
	// a slice has 3 hidden parts: a pointer to data, a length, and a capacity
	fmt.Println("---- len and cap ----")
	fmt.Println("length:", len(fruits))
	fmt.Println("capacity:", cap(fruits))

	// ---- nil slice: a slice with no underlying array yet ----
	fmt.Println("---- nil slice ----")
	var empty []int
	fmt.Println(empty, "is nil:", empty == nil, "len:", len(empty))

	// ---- slices SHARE memory: unlike arrays, assigning does NOT copy ----
	fmt.Println("---- slices share underlying data ----")
	original := []int{1, 2, 3}
	shared := original // both now point at the SAME underlying array
	shared[0] = 999
	fmt.Println("original:", original) // also changed! [999 2 3]
	fmt.Println("shared:", shared)

	// ---- append: adds elements, may or may not reuse the same memory ----
	fmt.Println("---- append ----")
	nums := []int{1, 2, 3}
	nums = append(nums, 4)    // add one element
	nums = append(nums, 5, 6) // add multiple elements
	fmt.Println(nums)

	// ---- append growing beyond capacity creates a NEW underlying array ----
	fmt.Println("---- append reallocation ----")
	small := make([]int, 0, 2) // length 0, capacity 2
	fmt.Println("before:", small, "len:", len(small), "cap:", cap(small))
	small = append(small, 1, 2, 3) // exceeds capacity 2, Go allocates a bigger array
	fmt.Println("after:", small, "len:", len(small), "cap:", cap(small))

	// ---- slicing a slice: [start:end], end is EXCLUSIVE ----
	fmt.Println("---- slicing [start:end] ----")
	letters := []string{"a", "b", "c", "d", "e"}
	fmt.Println(letters[1:3]) // [b c]  -> index 1 and 2, NOT 3
	fmt.Println(letters[:2])  // [a b]  -> from start up to (not including) index 2
	fmt.Println(letters[2:])  // [c d e] -> from index 2 to the end
	fmt.Println(letters[:])   // [a b c d e] -> the whole thing

	// ---- make(): create a slice with a specific length (and optional capacity) ----
	fmt.Println("---- make ----")
	zeros := make([]int, 4) // length 4, all zero-valued
	fmt.Println(zeros)

	// ---- copy(): explicitly duplicate elements into another slice ----
	fmt.Println("---- copy ----")
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 100
	fmt.Println("src:", src)
	fmt.Println("dst:", dst)

	// ---- 2D slices: slice of slices ----
	fmt.Println("---- 2D slice ----")
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(matrix)
}
