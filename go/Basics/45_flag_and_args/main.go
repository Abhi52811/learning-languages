package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// os.Args[0] is the program path; any extra command-line arguments follow it.
	fmt.Println("---- os.Args ----")
	fmt.Println("arg count:", len(os.Args))

	fmt.Println("---- flags ----")
	// A FlagSet lets this example parse a fixed list instead of the real command line.
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	name := fs.String("name", "Gopher", "your name")
	count := fs.Int("n", 1, "how many times to greet")
	verbose := fs.Bool("v", false, "verbose output")

	// In a real program, use flag.Parse() with os.Args[1:].
	if err := fs.Parse([]string{"-name", "Ann", "-n", "3", "-v", "extra"}); err != nil {
		fmt.Println("parse error:", err)
		return
	}
	fmt.Println("name:", *name, "count:", *count, "verbose:", *verbose)
	fmt.Println("leftover args:", fs.Args())

	fmt.Println("---- use the flags ----")
	for i := 0; i < *count; i++ {
		fmt.Println("hello", *name)
	}
}
