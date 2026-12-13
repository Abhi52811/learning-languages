package main

// grouped imports: idiomatic way to import multiple packages at once
import (
	"fmt"
	"math"
	m "math/rand" // import alias: use "m" instead of "rand" to call its functions
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	// fmt: formatted printing (already seen before)
	fmt.Println("---- fmt ----")
	fmt.Println("Hello from fmt")

	// strings: helpers for working with text
	fmt.Println("---- strings ----")
	fmt.Println(strings.ToUpper("go is fun"))          // GO IS FUN
	fmt.Println(strings.Contains("golang", "lang"))    // true
	fmt.Println(strings.Split("a,b,c", ","))           // [a b c]
	fmt.Println(strings.Join([]string{"a", "b"}, "-")) // a-b

	// strconv: convert between strings and numbers
	fmt.Println("---- strconv ----")
	num, err := strconv.Atoi("123") // Atoi = "ASCII to integer"
	if err != nil {
		fmt.Println("conversion failed:", err)
	}
	fmt.Println("converted:", num)
	fmt.Println(strconv.Itoa(456)) // Itoa = "integer to ASCII"

	// math: numeric constants and functions
	fmt.Println("---- math ----")
	fmt.Println(math.Sqrt(16))  // 4
	fmt.Println(math.Pi)        // 3.14159...
	fmt.Println(math.Max(3, 7)) // 7

	// math/rand, imported with alias "m"
	fmt.Println("---- math/rand (aliased as m) ----")
	fmt.Println(m.Intn(100)) // random number between 0 and 99

	// time: dates, durations, delays
	fmt.Println("---- time ----")
	now := time.Now()
	fmt.Println("current time:", now.Format("15:04:05"))

	// os: access to command-line args, environment, exit codes
	fmt.Println("---- os ----")
	fmt.Println("program args:", os.Args)
}
