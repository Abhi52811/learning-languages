package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// 1. strings: cleaning and checking text.
	s := "  Go is fun, Go is fast  "
	clean := strings.TrimSpace(s)
	fmt.Printf("%q\n", clean)
	fmt.Println(strings.ToUpper(clean))
	fmt.Println("contains 'fun':", strings.Contains(clean, "fun"))
	fmt.Println("starts with Go:", strings.HasPrefix(clean, "Go"))
	fmt.Println("index of 'fast':", strings.Index(clean, "fast"))
	fmt.Println("count of 'Go':", strings.Count(clean, "Go"))
	fmt.Println("replace first:", strings.Replace(clean, "Go", "Rust", 1))
	fmt.Println("replace all:", strings.ReplaceAll(clean, "Go", "Rust"))

	// 2. strings: splitting and joining.
	parts := strings.Split("a,b,c", ",")
	fmt.Println(len(parts), parts)
	fmt.Println(strings.Join(parts, " | "))
	fmt.Println(strings.Fields("  one   two\tthree "))
	fmt.Println(strings.TrimPrefix("prefix-name", "prefix-"))
	fmt.Println(strings.Trim("xxhixx", "x"))

	// 3. strings.Builder: efficient string building.
	var sb strings.Builder
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&sb, "%d;", i)
	}
	fmt.Println("builder:", sb.String(), "len:", sb.Len())

	// 4. strconv: text to numbers (errors must be checked).
	n, err := strconv.Atoi("42")
	fmt.Println("Atoi ok:", n, err)
	_, err = strconv.Atoi("4x2")
	fmt.Println("Atoi bad:", err)
	_, err = strconv.Atoi(" 42")
	fmt.Println("Atoi with space:", err)
	n, _ = strconv.Atoi(strings.TrimSpace(" 42 "))
	fmt.Println("after TrimSpace:", n)

	f, _ := strconv.ParseFloat("3.14", 64)
	b, _ := strconv.ParseBool("true")
	hex, _ := strconv.ParseInt("ff", 16, 64)
	fmt.Println("float:", f, "bool:", b, "hex ff:", hex)

	// Out-of-range values return the closest limit plus an error.
	small, err := strconv.ParseInt("300", 10, 8)
	fmt.Println("int8 300:", small, err)

	// 5. strconv: numbers to text.
	fmt.Println(strconv.Itoa(99) + "!")
	fmt.Println("binary of 255:", strconv.FormatInt(255, 2))
	fmt.Println("fixed decimals:", strconv.FormatFloat(3.14159, 'f', 2, 64))
	fmt.Println("quoted:", strconv.Quote("hi\n"))
}
