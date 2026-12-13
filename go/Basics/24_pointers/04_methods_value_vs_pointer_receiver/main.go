package main

import "fmt"

type Counter struct {
	count int
}

// VALUE receiver: method gets a COPY of the Counter - mutations don't persist
func (c Counter) IncrementByValue() {
	c.count++
	fmt.Println("inside IncrementByValue, c.count is now:", c.count)
}

// POINTER receiver: method gets the ADDRESS - mutations persist
func (c *Counter) IncrementByPointer() {
	c.count++
	fmt.Println("inside IncrementByPointer, c.count is now:", c.count)
}

// a read-only method can safely use a value receiver - nothing to mutate
func (c Counter) Describe() string {
	return fmt.Sprintf("Counter{count: %d}", c.count)
}

func main() {
	// ---- value receiver: the increment is lost ----
	fmt.Println("---- value receiver ----")
	c1 := Counter{count: 0}
	fmt.Println("before:", c1.count)
	c1.IncrementByValue()
	fmt.Println("after:", c1.count) // still 0

	// ---- pointer receiver: the increment persists ----
	fmt.Println("---- pointer receiver ----")
	c2 := Counter{count: 0}
	fmt.Println("before:", c2.count)
	c2.IncrementByPointer()         // Go auto-takes &c2 here, since c2 is addressable
	fmt.Println("after:", c2.count) // 1

	// ---- calling a pointer-receiver method on a VALUE variable still works ----
	// Go secretly rewrites c2.IncrementByPointer() to (&c2).IncrementByPointer()
	// this only works because c2 is a normal, addressable local variable
	fmt.Println("---- Go's automatic addressing ----")
	c2.IncrementByPointer()
	fmt.Println("after second call:", c2.count) // 2

	// ---- read-only methods: value receiver is fine, no mutation needed ----
	fmt.Println("---- value receiver for read-only methods ----")
	fmt.Println(c2.Describe())

	// ---- idiomatic rule: once a type has ANY pointer-receiver method, ----
	// keep using pointer receivers consistently across ALL its methods
	fmt.Println("---- consistency rule ----")
	fmt.Println("mixing value and pointer receivers on the same type is allowed by the compiler,")
	fmt.Println("but considered bad style - pick pointer receivers for the whole type if mutation is needed anywhere")
}
