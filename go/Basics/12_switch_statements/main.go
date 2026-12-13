package main

import "fmt"

func main() {
	// ---- basic switch ----
	// unlike C/Java, Go does NOT fall through to the next case automatically.
	// each case breaks on its own - no need to write "break" yourself.
	day := 3
	fmt.Println("---- basic switch ----")
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("some other day")
	}

	// ---- multiple values in one case ----
	fmt.Println("---- multiple values per case ----")
	switch day {
	case 1, 2, 3, 4, 5:
		fmt.Println("weekday")
	case 6, 7:
		fmt.Println("weekend")
	}

	// ---- switch with no condition: cleaner replacement for long if/else chains ----
	fmt.Println("---- switch true (no condition) ----")
	score := 72
	switch {
	case score >= 90:
		fmt.Println("grade: A")
	case score >= 75:
		fmt.Println("grade: B")
	case score >= 50:
		fmt.Println("grade: C")
	default:
		fmt.Println("grade: F")
	}

	// ---- switch with a short init statement, like if ----
	fmt.Println("---- switch with init statement ----")
	switch num := 10; {
	case num%2 == 0:
		fmt.Println("even")
	default:
		fmt.Println("odd")
	}

	// ---- fallthrough: force execution into the NEXT case ----
	// this is the opposite of C/Java: in Go you must opt IN to fallthrough
	fmt.Println("---- fallthrough ----")
	switch 1 {
	case 1:
		fmt.Println("case 1")
		fallthrough // forces case 2 to run too, even though 1 != 2
	case 2:
		fmt.Println("case 2 (ran because of fallthrough)")
	case 3:
		fmt.Println("case 3 (not reached)")
	}

	// ---- type switch: check the dynamic type held in an interface{} ----
	fmt.Println("---- type switch ----")
	values := []interface{}{10, "hello", true, 3.14}
	for _, v := range values {
		switch v.(type) {
		case int:
			fmt.Println("int:", v)
		case string:
			fmt.Println("string:", v)
		case bool:
			fmt.Println("bool:", v)
		default:
			fmt.Println("other type:", v)
		}
	}
}
