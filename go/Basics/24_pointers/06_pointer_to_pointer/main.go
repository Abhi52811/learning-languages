package main

import "fmt"

func main() {
	// ---- a pointer to a pointer: **int means "pointer to (pointer to int)" ----
	// rare in everyday code, but it shows pointers are just values - you can point at ANYTHING,
	// including another pointer
	fmt.Println("---- pointer to pointer ----")
	x := 10
	p := &x  // p is *int, holds x's address
	pp := &p // pp is **int, holds p's address (the address OF the pointer variable itself)

	fmt.Println("x:", x)
	fmt.Println("p (address of x):", p)
	fmt.Println("pp (address of p):", pp)

	// ---- dereferencing twice to get back to the original value ----
	fmt.Println("---- double dereference ----")
	fmt.Println("*p (value of x, via p):", *p)
	fmt.Println("**pp (value of x, via pp):", **pp)

	// ---- changing x through the double pointer ----
	fmt.Println("---- writing through a double pointer ----")
	**pp = 999
	fmt.Println("x is now:", x)

	// ---- a more realistic use: a function that needs to REASSIGN a pointer itself ----
	// this is the main practical reason **T shows up: to let a function point
	// the CALLER's pointer variable at something new
	fmt.Println("---- realistic use: reassigning a pointer from inside a function ----")
	var namePtr *string
	setToDefault(&namePtr) // pass the ADDRESS of the pointer variable itself
	fmt.Println("namePtr now points to:", *namePtr)
}

// takes a **string: "a pointer to a pointer-to-string", i.e. the address of a *string variable
// this lets the function change WHERE the caller's pointer variable points, not just its target's value
func setToDefault(name **string) {
	defaultName := "unknown"
	*name = &defaultName // *name is the caller's pointer variable; we repoint it
}
