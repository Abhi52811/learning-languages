package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	// ---- a pointer to a struct ----
	fmt.Println("---- &StructLiteral{} creates a value and gives its address ----")
	p := &Point{X: 1, Y: 2}
	fmt.Println("p:", p)   // fmt special-cases this: prints &{1 2}
	fmt.Println("*p:", *p) // the actual struct value: {1 2}

	// ---- Go auto-dereferences for field access: p.X is shorthand for (*p).X ----
	fmt.Println("---- field access through a pointer ----")
	fmt.Println("p.X:", p.X)       // shorthand
	fmt.Println("(*p).X:", (*p).X) // fully explicit, same result

	// ---- you can also take the address of an already-existing struct variable ----
	fmt.Println("---- &existingVariable ----")
	origin := Point{X: 0, Y: 0}
	ptr := &origin
	ptr.X = 5 // modifies "origin" directly, through the pointer
	fmt.Println("origin after ptr.X = 5:", origin)

	// ---- *ptr = ... replaces the WHOLE struct the pointer points at ----
	fmt.Println("---- replacing the whole struct via *ptr = ----")
	*ptr = Point{X: 100, Y: 200}
	fmt.Println("origin is now:", origin) // fully overwritten

	// ---- struct value vs struct pointer: assignment behaves differently ----
	fmt.Println("---- value assignment copies, pointer assignment shares ----")
	a := Point{X: 1, Y: 1}
	b := a // COPY - b is an independent struct
	b.X = 999
	fmt.Println("a (value, unaffected):", a)
	fmt.Println("b (value, changed):", b)

	c := &Point{X: 1, Y: 1}
	d := c // SHARED - d is the same pointer, same underlying struct
	d.X = 999
	fmt.Println("c (pointer, also changed!):", *c)
	fmt.Println("d (pointer, changed):", *d)
}
