package main

import "fmt"

func main() {

	// ---- strings ----
	fmt.Println("---- strings ----")
	var greeting string = "Hello, Go!"
	fmt.Println(greeting)
	fmt.Println("length:", len(greeting)) // number of bytes, not always characters

	// strings are indexed like arrays, but indexing gives a BYTE, not a character
	fmt.Println("first byte:", greeting[0])       // 72 (the byte value, not 'H')
	fmt.Printf("as character: %c\n", greeting[0]) // 'H' when printed with %c

	// concatenation with +
	first := "Go"
	second := "pher"
	fmt.Println("concatenated:", first+second)

	// multi-line / raw strings use backticks instead of quotes
	raw := `Line one
Line two
No escaping needed for \n here`
	fmt.Println("---- raw string ----")
	fmt.Println(raw)

	// ---- rune: a single Unicode character (int32 under the hood) ----
	fmt.Println("---- rune ----")
	var letter rune = 'G'
	fmt.Println(letter)                 // prints 71 (the Unicode code point)
	fmt.Printf("as char: %c\n", letter) // prints G

	// looping over a string gives you runes (real characters), not raw bytes
	fmt.Println("---- range over string ----")
	for index, char := range "Hi!" {
		fmt.Printf("index %d -> %c\n", index, char)
	}
}
