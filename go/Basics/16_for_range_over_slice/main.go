package main

import "fmt"

func main() {
	fruits := []string{"apple", "banana", "cherry"}

	// ---- for range gives you (index, value) on each iteration ----
	fmt.Println("---- index and value ----")
	for i, fruit := range fruits {
		fmt.Println(i, fruit)
	}

	// ---- index only: just drop the second variable ----
	fmt.Println("---- index only ----")
	for i := range fruits {
		fmt.Println(i)
	}

	// ---- value only: use _ (blank identifier) to ignore the index ----
	// Go requires every declared variable to be used, _ discards it on purpose
	fmt.Println("---- value only ----")
	for _, fruit := range fruits {
		fmt.Println(fruit)
	}

	// ---- range gives a COPY of each value, not a reference to it ----
	// mutating "fruit" here does NOT change the original slice
	fmt.Println("---- range copies values ----")
	nums := []int{1, 2, 3}
	for _, n := range nums {
		n = n * 100 // only changes the local copy
		fmt.Println(n)
	}
	// fmt.Println(n) // n is not defined here, it was only in the loop scope
	fmt.Println("nums unchanged:", nums)

	// ---- to actually modify the slice, index back into it ----
	fmt.Println("---- modifying via index ----")
	for i := range nums {
		nums[i] = nums[i] * 100
	}
	fmt.Println("nums modified:", nums)

	// ---- range also works over strings: gives (byte index, rune) ----
	// the index jumps by the byte-width of each character, not by 1
	fmt.Println("---- range over a string ----")
	word := "héllo"
	for i, r := range word {
		// %U means Unicode code point in the form U+1234
		// %d means the integer value of the rune (its Unicode code point as a decimal number)
		// %c means the character itself (the rune interpreted as a Unicode code point)
		fmt.Printf("index %d: %c (%U)\n", i, r, r)
	}

	// ==== ADVANCED ====

	// ---- range over a slice of structs copies the WHOLE struct each iteration ----
	// larger the struct, the more copying - a real cost in hot loops, and a common bug source
	type Point struct{ X, Y int }
	fmt.Println("---- range copies structs too ----")
	points := []Point{{1, 1}, {2, 2}, {3, 3}}
	for _, p := range points {
		p.X = 999 // mutates the local copy only
	}
	fmt.Println("points unchanged:", points)

	// fix #1: index into the slice to mutate the real element
	for i := range points {
		points[i].X = 999
	}
	fmt.Println("points mutated via index:", points)

	// fix #2: use a slice of pointers so the copy is just a pointer, cheap and mutable
	fmt.Println("---- range over a slice of pointers ----")
	pointerPoints := []*Point{{1, 1}, {2, 2}, {3, 3}}
	for _, p := range pointerPoints { // p is a copy of the pointer, still points at the same struct
		p.X = 999
	}
	for _, p := range pointerPoints {
		fmt.Println(*p)
	}

	// ---- range over a slice of slices (2D / jagged data) ----
	// rows can have different lengths - unlike a true matrix, nothing enforces equal width
	fmt.Println("---- nested range over [][]int ----")
	grid := [][]int{
		{1, 2, 3},
		{4, 5},
		{6, 7, 8, 9},
	}
	for row, cols := range grid {
		for col, val := range cols {
			fmt.Printf("grid[%d][%d] = %d\n", row, col, val)
		}
	}

	// ---- labeled break/continue: control an OUTER loop from inside a nested range ----
	// a plain break/continue only affects the innermost loop; a label lets you target the outer one
	fmt.Println("---- labeled continue over nested ranges ----")
rows:
	for row, cols := range grid {
		for _, val := range cols {
			if val == 5 {
				continue rows // skip the rest of this row, move to the next row
			}
			fmt.Printf("row %d, val %d\n", row, val)
		}
	}

	// ---- range expression is evaluated ONCE: appending during the loop doesn't extend it ----
	// Go snapshots the slice's length (and header) before the loop starts
	fmt.Println("---- appending during range doesn't change iteration count ----")
	data := []int{1, 2, 3}
	for _, v := range data {
		data = append(data, v*10) // grows the slice, but the range loop still only runs 3 times
	}
	fmt.Println("data after loop:", data)
}
