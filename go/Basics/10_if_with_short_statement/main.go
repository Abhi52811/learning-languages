package main

import "fmt"

func main() {
	// ---- syntax: if <init statement>; <condition> { ... } ----
	// the init statement runs ONCE, right before the condition is checked,
	// and anything declared there is scoped ONLY to the if/else blocks.
	fmt.Println("---- basic shape ----")
	if n := 42; n > 0 {
		fmt.Println("n is positive:", n)
	}
	// n is not visible here - it only existed inside that if block

	// ---- why use it: avoids polluting the outer scope with temp variables ----
	fmt.Println("---- scope isolation ----")
	x := 1
	if x := x * 100; x > 50 { // this "x" is a NEW variable, shadowing the outer x
		fmt.Println("inner x:", x)
	}
	fmt.Println("outer x unchanged:", x)

	// ---- comma-ok idiom with maps: check existence + get value at once ----
	fmt.Println("---- map comma-ok ----")
	ages := map[string]int{"Alice": 30, "Bob": 25}
	if age, ok := ages["Alice"]; ok {
		fmt.Println("found Alice, age:", age)
	}
	if _, ok := ages["Charlie"]; !ok {
		fmt.Println("Charlie not found")
	}

	// ---- comma-ok idiom with type assertions ----
	fmt.Println("---- type assertion comma-ok ----")
	var value interface{} = "hello" // interface{} can hold any type
	if str, ok := value.(string); ok {
		fmt.Println("value is a string:", str)
	}
	if _, ok := value.(int); !ok {
		fmt.Println("value is NOT an int")
	}

	// ---- common pattern: function returning (result, error) ----
	fmt.Println("---- function + error pattern ----")
	if total, err := safeDivide(20, 4); err == nil {
		fmt.Println("20 / 4 =", total)
	}
	if _, err := safeDivide(20, 0); err != nil {
		fmt.Println("error:", err)
	}

	// ---- chaining: init statement works the same with else/else if ----
	fmt.Println("---- works with else too ----")
	if remaining := 100 - 85; remaining > 20 {
		fmt.Println("plenty left:", remaining)
	} else if remaining > 0 {
		fmt.Println("running low:", remaining)
	} else {
		fmt.Println("nothing left")
	}

	// ---- limitation: only ONE simple statement is allowed before the ; ----
	// you cannot write: if a := 1; b := 2; a < b { ... } <- compile error
	// if you need multiple steps, do them on separate lines BEFORE the if
}

func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}
