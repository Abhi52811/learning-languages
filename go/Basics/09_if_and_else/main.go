package main

import "fmt"

func main() {
	// ---- basic if ----
	age := 20
	fmt.Println("---- basic if ----")
	if age >= 18 {
		fmt.Println("you are an adult")
	}

	// ---- if / else ----
	fmt.Println("---- if/else ----")
	if age < 13 {
		fmt.Println("child")
	} else {
		fmt.Println("not a child")
	}

	// ---- if / else if / else chain ----
	fmt.Println("---- if/else if/else ----")
	score := 72
	if score >= 90 {
		fmt.Println("grade: A")
	} else if score >= 75 {
		fmt.Println("grade: B")
	} else if score >= 50 {
		fmt.Println("grade: C")
	} else {
		fmt.Println("grade: F")
	}

	// ---- no parentheses needed around the condition ----
	// unlike C/Java (if (x > 0)), Go drops the parens: if x > 0 { ... }
	// braces { } are ALWAYS required, even for single-line bodies

	// ---- if with a short statement before the condition ----
	// this is a Go-specific pattern: run a statement, then check its result,
	// and the declared variable only exists inside the if/else blocks
	fmt.Println("---- if with init statement ----")
	if value := score * 2; value > 100 {
		fmt.Println("doubled value is over 100:", value)
	} else {
		fmt.Println("doubled value is:", value)
	}
	// fmt.Println(value) // <- compile error: value is out of scope here

	// ---- common pattern: error checking with the init statement ----
	fmt.Println("---- error-checking pattern ----")
	if result, err := divide(10, 2); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", result)
	}

	if _, err := divide(10, 0); err != nil {
		fmt.Println("error:", err)
	}

	// ---- combining logical operators in conditions ----
	fmt.Println("---- combined conditions ----")
	temperature := 28
	isSunny := true
	if temperature > 25 && isSunny {
		fmt.Println("good day for a walk")
	}

	// ---- nested if ----
	fmt.Println("---- nested if ----")
	hasTicket := true
	hasID := true
	if hasTicket {
		if hasID {
			fmt.Println("entry allowed")
		} else {
			fmt.Println("need ID")
		}
	} else {
		fmt.Println("need a ticket")
	}
}

// returns a result and an error; nil error means success (common Go pattern)
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %d by zero", a)
	}
	return a / b, nil
}
