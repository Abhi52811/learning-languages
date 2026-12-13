package main

import "fmt"

type Item struct {
	Name string
}

func main() {
	// ---- mistake #1: nil pointer dereference ----
	fmt.Println("---- mistake 1: forgetting to check for nil ----")
	safelyRun("nil dereference", func() {
		var item *Item
		fmt.Println(item.Name) // panics - item is nil
	})

	// ---- mistake #2: comparing pointers when you meant to compare VALUES ----
	fmt.Println("---- mistake 2: pointer equality vs value equality ----")
	a := &Item{Name: "sword"}
	b := &Item{Name: "sword"}          // same field values, but a DIFFERENT struct in memory
	fmt.Println("a == b:", a == b)     // false! different addresses
	fmt.Println("*a == *b:", *a == *b) // true - comparing the actual VALUES

	// ---- mistake #3: thinking you need a pointer for slices/maps (you usually don't) ----
	fmt.Println("---- mistake 3: unnecessary pointers to slices/maps ----")
	fmt.Println("slices and maps already behave like references for read/write access -")
	fmt.Println("only use *[]T or *map[K]V when the function must change WHICH slice/map")
	fmt.Println("the caller's variable refers to (e.g. via append or reassignment), not just its contents")

	// ---- mistake #4: forgetting that a pointer receiver mutates shared state in unexpected places ----
	fmt.Println("---- mistake 4: shared mutable state via pointers ----")
	original := &Item{Name: "shield"}
	alias := original // NOT a copy - both variables point at the same Item
	alias.Name = "broken shield"
	fmt.Println("original.Name (also changed!):", original.Name)

	// ---- mistake #5: over-using pointers for tiny, cheap-to-copy values ----
	fmt.Println("---- mistake 5: pointers for tiny values add needless indirection ----")
	fmt.Println("for small types like int, bool, or small structs, passing BY VALUE is")
	fmt.Println("often simpler, safer (no aliasing surprises), and just as fast")

	// ---- mistake #6: expecting *T and T to be interchangeable for method sets ----
	fmt.Println("---- mistake 6: method sets differ between T and *T ----")
	fmt.Println("a value of type T only has access to methods with VALUE receivers")
	fmt.Println("(unless it's an addressable variable, where Go auto-takes the address for you)")
	fmt.Println("a value of type *T has access to BOTH value and pointer receiver methods")
}

func safelyRun(label string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "- recovered from panic:", r)
		}
	}()
	fn()
}
