package main

import "fmt"

func main() {
	// ---- classic 3-part for loop: init; condition; post ----
	// Go has only ONE looping keyword: "for". No separate while/do-while.
	fmt.Println("---- classic for ----")
	for i := 0; i < 5; i++ {
		fmt.Println("i:", i)
	}

	// ---- "while" style: drop the init and post parts ----
	fmt.Println("---- while-style for ----")
	count := 0
	for count < 3 {
		fmt.Println("count:", count)
		count++
	}

	// ---- infinite loop: drop everything, must break manually ----
	fmt.Println("---- infinite loop with break ----")
	n := 0
	for {
		if n >= 3 {
			break // exits the loop immediately
		}
		fmt.Println("n:", n)
		n++
	}

	// ---- continue: skip to the next iteration ----
	fmt.Println("---- continue ----")
	for i := 0; i < 6; i++ {
		if i%2 == 0 {
			continue // skip even numbers, jump straight to i++
		}
		fmt.Println("odd:", i)
	}

	// ---- nested loops + labeled break ----
	// a label lets break/continue target an OUTER loop, not just the closest one
	fmt.Println("---- labeled break ----")
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				break outer // stops BOTH loops, not just the inner one
			}
			fmt.Println("i:", i, "j:", j)
		}
	}

	// ---- labeled continue ----
	fmt.Println("---- labeled continue ----")
outerLoop:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outerLoop // skips rest of inner loop, resumes outer loop
			}
			fmt.Println("i:", i, "j:", j)
		}
	}

	// ---- multiple loop variables, like a C-style for ----
	fmt.Println("---- multiple variables ----")
	for i, j := 0, 10; i < 3; i, j = i+1, j-1 {
		fmt.Println("i:", i, "j:", j)
	}
}
