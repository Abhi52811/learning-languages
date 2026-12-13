package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	// ---- new(T): allocates a zero-valued T and returns a pointer to it ----
	// new(int) is roughly equivalent to: x := 0; p := &x  -  but in one step, no named variable
	fmt.Println("---- new(int) ----")
	p := new(int)
	fmt.Println("p:", p)   // an address
	fmt.Println("*p:", *p) // 0 - the zero value of int

	*p = 42
	fmt.Println("*p after assignment:", *p)

	// ---- new() with a struct: gives a pointer to a zero-valued struct ----
	fmt.Println("---- new(Point) ----")
	pt := new(Point)
	fmt.Println("pt:", pt) // &{0 0}
	pt.X = 5
	fmt.Println("pt after pt.X = 5:", pt)

	// ---- new(Point) vs &Point{} : they end up equivalent for a zero-valued struct ----
	fmt.Println("---- new(Point) vs &Point{} ----")
	a := new(Point)
	b := &Point{}
	fmt.Println("a:", a, "b:", b)
	fmt.Println("*a == *b:", *a == *b) // true - both are zero-valued Points

	// ---- why &Point{...} is used far more often in practice ----
	// new() can't set field values in the same expression - you'd need new() then
	// separate assignment lines, whereas &Point{X: 1, Y: 2} does both in one step
	fmt.Println("---- why &T{} is more common ----")
	c := &Point{X: 1, Y: 2} // one line, fields set immediately
	fmt.Println("c:", c)
	fmt.Println("*c:", *c)

	// ---- new() is mostly seen with basic types where there's no literal syntax needed ----
	fmt.Println("---- new() is still occasionally useful for simple types ----")
	count := new(int)
	*count++
	*count++
	fmt.Println("count:", *count)
}
