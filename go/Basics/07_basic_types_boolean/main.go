package main

import "fmt"

func main() {
	// ---- bool: only two possible values ----
	var isGoFun bool = true
	var isRaining = false // inferred as bool
	fmt.Println("---- basics ----")
	fmt.Println(isGoFun, isRaining)

	// zero value of bool is false
	var defaultBool bool
	fmt.Println("zero value:", defaultBool)

	// ---- logical operators ----
	fmt.Println("---- logical operators ----")
	a, b := true, false
	fmt.Println("a && b (AND):", a && b) // true only if BOTH are true
	fmt.Println("a || b (OR):", a || b)  // true if AT LEAST ONE is true
	fmt.Println("!a (NOT):", !a)         // flips true/false

	// ---- comparison operators return bool ----
	fmt.Println("---- comparisons return bool ----")
	x, y := 10, 20
	fmt.Println(x == y)  // equal to
	fmt.Println(x != y)  // not equal to
	fmt.Println(x > y)   // greater than
	fmt.Println(x < y)   // less than
	fmt.Println(x >= 10) // greater than or equal to
	fmt.Println(y <= 20) // less than or equal to

	// ---- no truthy/falsy values in Go ----
	// unlike JS/Python, only an actual bool can be used in conditions.
	// 0, "", nil are NOT automatically treated as false.
	num := 0
	if num == 0 { // must explicitly compare; "if num" alone is a compile error
		fmt.Println("---- no truthy/falsy ----")
		fmt.Println("num is zero, but you must write the comparison yourself")
	}

	// ---- bools can't be converted from/to numbers directly ----
	// var n int = int(isGoFun) // <- this is a compile error in Go
	// you must use an if/else to turn a bool into a number, e.g.:
	var asNumber int
	if isGoFun {
		asNumber = 1
	} else {
		asNumber = 0
	}
	fmt.Println("---- manual bool to int ----")
	fmt.Println(asNumber)

	// ---- short-circuit evaluation ----
	fmt.Println("---- short-circuit ----")
	fmt.Println(checkFalse() && checkTrue()) // checkTrue() never runs, since the result is already false

	// ---- operator precedence: && binds tighter than || ----
	// without parens this reads as: true || (false && false) -> true
	fmt.Println("---- operator precedence ----")
	a, b, c := true, false, false // variables avoid vet's constant-expression warning
	fmt.Println(a || b && c)      // true  (&& evaluated first)
	fmt.Println((a || b) && c)    // false (explicit parens change the result)

	// ---- De Morgan's laws: flipping AND/OR with NOT ----
	fmt.Println("---- De Morgan's laws ----")
	p, q := true, false
	fmt.Println(!(p && q) == (!p || !q)) // always true
	fmt.Println(!(p || q) == (!p && !q)) // always true

	// ---- bools in a slice: track multiple flags ----
	fmt.Println("---- slice of bools ----")
	tasksDone := []bool{true, true, false, true}
	allDone := true
	for _, done := range tasksDone {
		if !done {
			allDone = false
			break // stop early, no need to check the rest
		}
	}
	fmt.Println("all tasks done?", allDone)

	// ---- bool as a map value: a cheap "set" of unique items ----
	fmt.Println("---- bool as a set ----")
	seen := map[string]bool{}
	for _, word := range []string{"go", "is", "fun", "go"} {
		if seen[word] {
			fmt.Println(word, "is a duplicate")
			continue
		}
		seen[word] = true
	}

	// ---- combining comparisons into one validation function ----
	fmt.Println("---- validation function ----")
	fmt.Println("age 15 valid?", isValidAge(15))
	fmt.Println("age 25 valid?", isValidAge(25))
	fmt.Println("age 130 valid?", isValidAge(130))
}

// returns true only if age is a believable human age
func isValidAge(age int) bool {
	return age >= 0 && age <= 120
}

func checkFalse() bool {
	fmt.Println("checkFalse() was called")
	return false
}

func checkTrue() bool {
	fmt.Println("checkTrue() was called") // this line won't print, due to short-circuiting
	return true
}
