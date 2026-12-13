package main

import (
	"fmt"
	"regexp"
)

func main() {
	fmt.Println("---- MatchString ----")
	email := regexp.MustCompile(`^[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
	fmt.Println(email.MatchString("ann@example.com"), email.MatchString("bad@"))

	fmt.Println("---- FindAllString ----")
	digits := regexp.MustCompile(`\d+`)
	fmt.Println(digits.FindAllString("a1 b22 c333", -1))

	fmt.Println("---- capture groups ----")
	date := regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})`)
	// Index 0 is the whole match; 1 to 3 are the groups.
	m := date.FindStringSubmatch("released 2024-05-17")
	fmt.Println(m[1], m[2], m[3])

	fmt.Println("---- ReplaceAllString ----")
	fmt.Println(date.ReplaceAllString("2024-05-17", "$3/$2/$1"))

	fmt.Println("---- invalid pattern ----")
	_, err := regexp.Compile(`(`)
	fmt.Println("bad pattern error:", err != nil)
}
