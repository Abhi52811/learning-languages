package main

import "fmt"

func main() {
	// ---- declaring an array: fixed size is part of its TYPE ----
	// [5]int and [10]int are DIFFERENT types, not interchangeable
	fmt.Println("---- declaration ----")
	var nums [5]int // zero-valued array: [0 0 0 0 0]
	fmt.Println(nums)

	// ---- array literal: declare + fill with values ----
	fmt.Println("---- array literal ----")
	fruits := [3]string{"apple", "banana", "cherry"}
	fmt.Println(fruits)

	// ---- let Go count the size for you with "..." ----
	fmt.Println("---- auto-sized array ----")
	colors := [...]string{"red", "green", "blue"}
	fmt.Println(colors, "length:", len(colors))

	// ---- indexing: 0-based, same as most languages ----
	fmt.Println("---- indexing ----")
	fmt.Println("first fruit:", fruits[0])
	fmt.Println("last fruit:", fruits[len(fruits)-1])

	// ---- modifying an element ----
	fmt.Println("---- modifying ----")
	fruits[1] = "blueberry"
	fmt.Println(fruits)

	// ---- out-of-bounds access is a RUNTIME panic, not silently ignored ----
	// fmt.Println(fruits[10]) // <- would crash: "index out of range"

	// ---- looping over an array ----
	fmt.Println("---- loop with range ----")
	for index, value := range colors {
		fmt.Println(index, "->", value)
	}

	// ---- arrays are VALUES in Go: assigning COPIES the whole array ----
	// this is different from JS/Python, where arrays are references
	fmt.Println("---- arrays copy on assignment ----")
	original := [3]int{1, 2, 3}
	copyArr := original
	copyArr[0] = 999
	fmt.Println("original:", original) // unaffected, still [1 2 3]
	fmt.Println("copyArr:", copyArr)   // [999 2 3]

	// ---- same copy behavior when passed to a function ----
	fmt.Println("---- arrays copy into functions too ----")
	modifyArray(original)
	fmt.Println("original after function call:", original) // still unchanged

	// ---- comparing arrays directly with == (only works if same size + type) ----
	fmt.Println("---- array comparison ----")
	a := [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	fmt.Println("a == b:", a == b)

	// ---- multi-dimensional arrays ----
	fmt.Println("---- 2D array ----")
	var grid [2][3]int
	grid[0][0] = 1
	grid[1][2] = 9
	fmt.Println(grid)
}

func modifyArray(arr [3]int) {
	arr[0] = 111 // only changes the local COPY, not the caller's array
}
