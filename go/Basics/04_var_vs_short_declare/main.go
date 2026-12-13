package main

import "fmt"

// package-level variable: must use "var", := is NOT allowed outside functions
var packageLevel = "I'm visible to every function in this file"

func main() {
	// 1. var: works everywhere, type can be explicit or inferred
	var a int = 10
	var b = 20 // type inferred as int

	// 2. := short declaration: only works INSIDE functions, type always inferred
	c := 30

	fmt.Println("a:", a, "b:", b, "c:", c)
	fmt.Println(packageLevel)

	// 3. var is required when you want a zero value (no initial value)
	var count int // starts at 0
	fmt.Println("count (zero value):", count)
	// count := // <- this would be a compile error, := needs a value

	// 4. := can declare multiple variables at once, var can too
	x, y := 1, 2
	var p, q = 3, 4
	fmt.Println("x:", x, "y:", y, "p:", p, "q:", q)

	// 5. := allows re-declaring IF at least one variable on the left is new
	x, z := 100, 200 // x is reused, z is new -> allowed
	fmt.Println("x:", x, "z:", z)

	// 6. := cannot be used again if ALL variables already exist
	// x, y := 5, 6 // <- compile error: no new variables on left side

	// 7. var inside a block creates a NEW variable that shadows the outer one
	{
		var a = "shadowed string" // this "a" is different from the outer int "a"
		fmt.Println("inner a:", a)
	}
	fmt.Println("outer a still:", a)

	printSummary()
}

// package-level var is reachable from any function in this file
func printSummary() {
	fmt.Println("from another function:", packageLevel)
}
