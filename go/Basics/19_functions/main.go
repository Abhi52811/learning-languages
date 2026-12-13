package main

import "fmt"

func main() {
	// ---- basic function call ----
	fmt.Println("---- basic function ----")
	fmt.Println(add(2, 3))

	// ---- multiple return values: very common in Go, often (result, error) ----
	fmt.Println("---- multiple return values ----")
	q, r := divide(17, 5)
	fmt.Println("17/5 ->", q, "remainder", r)

	// ---- error as a normal return value, not an exception ----
	// Go has no try/catch - functions that can fail just return an error alongside the result
	fmt.Println("---- error as a value ----")
	result, err := safeDivide(10, 0)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", result)
	}
	result, err = safeDivide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", result)
	}

	// ---- named return values: pre-declared result variables, returned via bare "return" ----
	// useful for self-documenting signatures and for mutating results inside defer (see below)
	fmt.Println("---- named returns ----")
	area, perimeter := rectangleStats(4, 5)
	fmt.Println("area:", area, "perimeter:", perimeter)

	// ---- variadic functions: accept a variable number of trailing arguments ----
	// inside the function, the parameter behaves like a normal slice
	fmt.Println("---- variadic ----")
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum()) // zero args is fine, prints 0

	// a slice can be "spread" into a variadic call using ...
	nums := []int{10, 20, 30, 40}
	fmt.Println(sum(nums...))

	// ---- functions are values: can be stored in variables, passed around, returned ----
	fmt.Println("---- functions as values ----")
	var op func(int, int) int = add
	fmt.Println("op(3,4):", op(3, 4))
	op = multiply
	fmt.Println("op(3,4):", op(3, 4))

	// ---- higher-order functions: take a function as a parameter ----
	fmt.Println("---- higher-order functions ----")
	fmt.Println("apply(add, 2, 3):", apply(add, 2, 3))
	fmt.Println("apply(multiply, 2, 3):", apply(multiply, 2, 3))

	// ---- closures: an anonymous function that "closes over" variables from its scope ----
	// each call to makeCounter creates a NEW, independent "count" variable - not shared globally
	fmt.Println("---- closures ----")
	counterA := makeCounter()
	counterB := makeCounter()
	fmt.Println(counterA()) // 1
	fmt.Println(counterA()) // 2
	fmt.Println(counterB()) // 1 - independent state from counterA

	// ---- anonymous function literal, called immediately (IIFE-style) ----
	fmt.Println("---- immediately invoked function ----")
	squareOfFive := func(n int) int { return n * n }(5)
	fmt.Println(squareOfFive)

	// ---- defer + named returns: defer can modify the named result AFTER the return statement runs ----
	// this is how Go code commonly recovers from panics or adjusts an error right before returning
	fmt.Println("---- defer modifying a named return ----")
	fmt.Println(doubleIfPositive(5))
	fmt.Println(doubleIfPositive(-3))

	// ---- recursion ----
	fmt.Println("---- recursion ----")
	fmt.Println("factorial(5):", factorial(5))
}

func add(a, b int) int {
	return a + b
}

func multiply(a, b int) int {
	return a * b
}

// multiple return values: (quotient, remainder)
func divide(a, b int) (int, int) {
	return a / b, a % b
}

// returning an error alongside the result is Go's standard error-handling pattern
func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %d by zero", a)
	}
	return a / b, nil
}

// named return values: "area" and "perimeter" are declared in the signature,
// pre-initialized to their zero values, and returned automatically by a bare "return"
func rectangleStats(width, height int) (area, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return // returns area and perimeter automatically
}

// variadic parameter: "nums ...int" collects any number of int arguments into a []int
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// a parameter typed as a function signature
func apply(op func(int, int) int, a, b int) int {
	return op(a, b)
}

// makeCounter returns a closure: a function value bound to its own "count" variable
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// defer can still modify a named return value because the return "slot" already exists
// by the time deferred functions run - this only works because the return value is named
func doubleIfPositive(n int) (result int) {
	defer func() {
		if result > 0 {
			result = result * 2
		}
	}()
	result = n
	return
}

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}
