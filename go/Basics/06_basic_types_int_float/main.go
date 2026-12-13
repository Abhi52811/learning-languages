package main

import "fmt"

func main() {
	// ---- numeric types ----
	// int/uint size depends on your machine (32 or 64 bit), usually 64-bit today
	var i int = -10
	var u uint = 10 // unsigned: only 0 and positive numbers allowed

	// fixed-size integers: use these when size/memory matters
	var i8 int8 = 127     // range: -128 to 127
	var i16 int16 = 32000 // range: -32768 to 32767
	var i32 int32 = 100000
	var i64 int64 = 9999999999

	// floating point numbers
	var f32 float32 = 3.14
	var f64 float64 = 3.1415926535 // default float type, more precise

	// byte = alias for uint8, used for raw data (like a single ASCII character)
	var by byte = 'A' // 65

	fmt.Println("---- numeric types ----")
	fmt.Println(i, u, i8, i16, i32, i64, f32, f64, by)

	// ---- arithmetic operators ----
	a, b := 10, 3
	fmt.Println("---- arithmetic ----")
	fmt.Println("a + b =", a+b)
	fmt.Println("a - b =", a-b)
	fmt.Println("a * b =", a*b)
	fmt.Println("a / b =", a/b) // integer division: drops the remainder
	fmt.Println("a % b =", a%b) // modulo: the remainder

	// ---- integer division vs float division ----
	fmt.Println("---- int vs float division ----")
	fmt.Println(10 / 3)          // 3 -> int / int = int (truncated)
	fmt.Println(10.0 / 3.0)      // 3.333... -> float / float = float
	fmt.Println(float64(10) / 3) // 3.333... -> converting one side makes it float math

	// ---- increment / decrement (statements, not expressions) ----
	fmt.Println("---- increment/decrement ----")
	count := 5
	count++ // same as count = count + 1
	count--
	count += 10 // same as count = count + 10
	fmt.Println("count:", count)
	// NOTE: Go has no x++ as an expression, e.g. you cannot write fmt.Println(count++)

	// ---- integer overflow: fixed-size ints wrap around silently ----
	fmt.Println("---- overflow ----")
	var small int8 = 127 // max value for int8
	small++
	fmt.Println("int8 overflowed:", small) // wraps to -128, no error/crash

	// ---- float precision issues ----
	fmt.Println("---- float precision ----")
	// prints exactly 0.3 here: Go computes untyped constant expressions like this
	// at compile time with high precision, then rounds once to float64.
	// (in JS, 0.1 and 0.2 are each rounded to float64 BEFORE adding, giving 0.30000000000000004)
	fmt.Println(0.1 + 0.2)

	x := 0.1
	y := 0.2
	fmt.Println(x + y) // here x and y are already float64 variables, so the classic rounding issue shows up

	// ---- comparing numbers ----
	fmt.Println("---- comparisons ----")
	fmt.Println(a > b, a < b, a == b, a != b)

	// ---- converting between int and float ----
	fmt.Println("---- conversions ----")
	var whole int = 7
	var asFloat float64 = float64(whole)
	var backToInt int = int(asFloat / 2) // float division then truncate back to int
	fmt.Println("whole:", whole, "asFloat:", asFloat, "backToInt:", backToInt)
}
