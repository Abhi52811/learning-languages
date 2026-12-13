package main

import "fmt"

// const can be declared at package level too, like var
const AppName = "MyGoApp"

// grouped constants, like grouped var
const (
	MaxUsers = 100
	MinUsers = 1
)

// iota: auto-incrementing counter, only usable inside a const block.
// it starts at 0 and increases by 1 for each line in the block.
const (
	Sunday    = iota // 0
	Monday           // 1 (repeats the same expression as the line above)
	Tuesday          // 2
	Wednesday        // 3
	Thursday         // 4
	Friday           // 5
	Saturday         // 6
)

// iota with math: build related constants from a formula
const (
	_  = iota             // skip 0 using blank identifier
	KB = 1 << (10 * iota) // 1 << 10  = 1024
	MB                    // 1 << 20  = 1048576
	GB                    // 1 << 30  = 1073741824
)

func main() {
	fmt.Println("---- basic const ----")
	const pi = 3.14159
	fmt.Println(AppName, MaxUsers, MinUsers, pi)

	// pi = 3.14 // <- compile error: cannot assign to pi (constants never change)

	fmt.Println("---- const must be known at compile time ----")
	// const now = time.Now() // <- compile error: function calls aren't allowed in const

	fmt.Println("---- typed vs untyped constants ----")
	const untypedNum = 10 // untyped: flexible, can be used as int, float64, etc.
	var asInt int = untypedNum
	var asFloat float64 = untypedNum // works because untypedNum has no fixed type yet
	fmt.Println(asInt, asFloat)

	const typedNum int = 10 // typed: locked to int from now on
	var _ int = typedNum
	// var wontWork float64 = typedNum // <- compile error: typedNum is strictly an int now

	fmt.Println("---- iota: days of week ----")
	fmt.Println(Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, Saturday)

	fmt.Println("---- iota: byte sizes ----")
	fmt.Println("KB:", KB)
	fmt.Println("MB:", MB)
	fmt.Println("GB:", GB)

	fmt.Println("---- using const for fixed-size arrays ----")
	const gridSize = 3
	var grid [gridSize][gridSize]int // array size must be a constant, not a variable
	fmt.Println(grid)
}
