package main

import "fmt"

func main() {
	// var declaration with explicit type
	var name string = "Gopher"
	var age int = 5

	// var declaration with inferred type
	var isLearning = true

	// short declaration (only inside functions)
	language := "Go"

	// multiple declarations at once
	var (
		height float64 = 1.75
		weight float64 = 70.5
	)

	// zero values: declared but not initialized
	var count int
	var price float64
	var active bool
	var message string

	// constants (value can't change after declaration)
	const pi = 3.14159

	fmt.Println("name:", name)
	fmt.Println("age:", age)
	fmt.Println("isLearning:", isLearning)
	fmt.Println("language:", language)
	fmt.Println("height:", height, "weight:", weight)
	fmt.Println("zero values ->", count, price, active, message)
	fmt.Println("pi:", pi)

	// type conversion: Go requires explicit conversion between types
	var whole int = 42
	var decimal float64 = float64(whole)
	var text string = fmt.Sprintf("%d", whole)

	fmt.Println("whole:", whole, "decimal:", decimal, "text:", text)

	// %T verb prints the type of a value
	fmt.Printf("types -> name:%T age:%T isLearning:%T height:%T\n", name, age, isLearning, height)

	// more format verbs
	letter := 'A' // rune (int32 under the hood)

	fmt.Printf("%%f (float):        %f\n", pi)
	fmt.Printf("%%.2f (2 decimals): %.2f\n", pi)
	fmt.Printf("%%c (char):         %c\n", letter)
	fmt.Printf("%%x (hex):          %x\n", whole)
	fmt.Printf("%%o (octal):        %o\n", whole)
	fmt.Printf("%%b (binary):       %b\n", whole)
	fmt.Printf("%%q (quoted string):%q\n", name)
	fmt.Printf("%%%% (literal %%):   100%%\n")

	// struct example for %v, %+v and %#v
	type Person struct {
		Name string
		Age  int
	}
	p := Person{Name: "Go", Age: 5}

	fmt.Printf("%%v (struct):       %v\n", p)
	fmt.Printf("%%+v (with fields): %+v\n", p)
	fmt.Printf("%%#v (go syntax):   %#v\n", p)
}
