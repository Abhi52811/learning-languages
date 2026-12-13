package main

import "fmt"

func main() {
	// ---- every variable lives somewhere in memory, at an "address" ----
	fmt.Println("---- a normal variable ----")
	age := 30
	fmt.Println("age:", age)

	// ---- & gives you the ADDRESS of a variable - not its value ----
	fmt.Println("---- & : address-of ----")
	fmt.Println("&age:", &age) // prints something like 0xc0000140a0

	// ---- a pointer is a variable that HOLDS an address ----
	// "*int" is the TYPE: "a pointer to an int"
	fmt.Println("---- storing an address in a pointer variable ----")
	var p *int = &age
	p2 := &age
	// var p3 int = &age // ERROR: cannot use &age (type *int) as type int in assignment
	fmt.Println("p (the address it holds):", p)
	fmt.Println("p2 (the address it holds):", p2)

	// ---- * (in front of a pointer VALUE) means "go to that address, give me what's there" ----
	// this is called DEREFERENCING
	fmt.Println("---- * : dereference ----")
	fmt.Println("*p (the value at that address):", *p) // 30, same as age

	// ---- writing through a pointer changes the ORIGINAL variable ----
	fmt.Println("---- writing through a pointer ----")
	*p = 99
	fmt.Println("age is now:", age) // 99 - changed via the pointer!
	fmt.Println("*p is now:", *p)   // also 99 - same memory, two ways to see it
	fmt.Println("p is now:", p)     // same memory

	// ---- the zero value of a pointer is nil (it points at nothing) ----
	fmt.Println("---- zero value: nil ----")
	var q *int
	fmt.Println("q:", q, "q == nil:", q == nil)

	// ---- two pointers can point at the SAME variable ----
	fmt.Println("---- two pointers, same address ----")
	r := &age
	fmt.Println("p == r:", p == r) // true - both hold age's address
	*r = 1000
	fmt.Println("now *p is also:", *p) // 1000 - same underlying memory

	// ---- short summary table, printed ----
	fmt.Println("---- cheat sheet ----")
	fmt.Println("&x           -> address of x (produces a pointer)")
	fmt.Println("*p           -> value at the address p holds (dereference)")
	fmt.Println("*T           -> the TYPE \"pointer to T\", used in declarations")
	fmt.Println("var p *int   -> declares p as a pointer-to-int, starts nil")
}
