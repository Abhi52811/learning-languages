package main

import "fmt"

type Box struct {
	value int
}

// value parameter: Go copies the Box when this function is called
func changeByValue(b Box) {
	b.value = 100 // only changes the copy
}

// pointer parameter: Go copies the ADDRESS, but that address points at the real Box
func changeByPointer(b *Box) {
	b.value = 100 // reaches through the pointer, changes the real Box
}

// same idea with a basic int, no struct involved
func doubleByValue(n int) {
	n = n * 2 // only changes the local copy of n
}

func doubleByPointer(n *int) {
	*n = *n * 2 // dereference to read AND write the real variable
}

func main() {
	// ---- passing a struct by value: caller is unaffected ----
	fmt.Println("---- pass by value ----")
	box1 := Box{value: 1}
	fmt.Println("before:", box1)
	changeByValue(box1)
	fmt.Println("after changeByValue:", box1) // still {value:1}

	// ---- passing a struct by pointer: caller IS affected ----
	fmt.Println("---- pass by pointer ----")
	box2 := Box{value: 1}
	fmt.Println("before:", box2)
	changeByPointer(&box2)                      // must explicitly pass the address
	fmt.Println("after changeByPointer:", box2) // {value:100}

	// ---- the exact same lesson, with a plain int instead of a struct ----
	fmt.Println("---- same idea with int ----")
	n := 5
	doubleByValue(n)
	fmt.Println("after doubleByValue:", n) // still 5

	doubleByPointer(&n)
	fmt.Println("after doubleByPointer:", n) // 10

	// ---- rule of thumb ----
	fmt.Println("---- rule of thumb ----")
	fmt.Println("if the function needs to MODIFY the caller's data -> use a pointer parameter")
	fmt.Println("if the function only READS data            -> a value parameter is simpler and safer")
}
