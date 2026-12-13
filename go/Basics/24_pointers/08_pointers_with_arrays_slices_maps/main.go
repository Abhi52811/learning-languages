package main

import "fmt"

func main() {
	// ---- arrays are VALUES: copying an array copies all its elements ----
	fmt.Println("---- arrays are value types ----")
	arr1 := [3]int{1, 2, 3}
	arr2 := arr1 // full copy, independent
	arr2[0] = 999
	fmt.Println("arr1 (unaffected):", arr1)
	fmt.Println("arr2 (changed):", arr2)

	// ---- a pointer to an array lets you share/mutate the ORIGINAL array ----
	fmt.Println("---- pointer to an array ----")
	arr3 := [3]int{1, 2, 3}
	arrPtr := &arr3
	arrPtr[0] = 999 // Go auto-dereferences: shorthand for (*arrPtr)[0] = 999
	fmt.Println("arr3 (changed through pointer):", arr3)

	// ---- slices, by contrast, ALREADY behave like they share data - no pointer needed ----
	// a slice header (pointer+len+cap) is copied, but that pointer still targets the SAME array
	fmt.Println("---- slices already share underlying data ----")
	s1 := []int{1, 2, 3}
	s2 := s1 // copies the slice HEADER only, not the underlying array
	s2[0] = 999
	fmt.Println("s1 (ALSO changed!):", s1)
	fmt.Println("s2 (changed):", s2)

	// ---- so why would you ever use a *[]int (pointer to a slice)? ----
	// mainly when a function needs to change the LENGTH the caller sees (e.g. via append),
	// since append() may return a different slice header - reassigning through a pointer
	// is how that new header reaches the caller's variable
	fmt.Println("---- pointer to a slice: letting a function append for you ----")
	nums := []int{1, 2, 3}
	appendViaPointer(&nums, 4, 5)
	fmt.Println("nums after appendViaPointer:", nums)

	// ---- maps are reference-like too, but you CAN still take a pointer to a map variable ----
	// this is rarer, mostly useful for the same "let a function reassign it to nil" scenarios
	fmt.Println("---- pointer to a map ----")
	m := map[string]int{"a": 1}
	resetIfEmpty(&m)
	fmt.Println("m:", m)

	empty := map[string]int{}
	resetIfEmpty(&empty)
	fmt.Println("empty after reset:", empty)
}

// without a pointer, "nums = append(nums, ...)" inside this function would only
// update the LOCAL copy of the slice header - the caller would never see the new elements
func appendViaPointer(nums *[]int, values ...int) {
	*nums = append(*nums, values...)
}

func resetIfEmpty(m *map[string]int) {
	if len(*m) == 0 {
		*m = map[string]int{"default": 0}
	}
}
