package main

import "fmt"

func main() {
	// ---- the comma-ok idiom: a two-value form that reports success alongside the result ----
	// Go reuses this exact pattern in several unrelated places - map lookups, type assertions,
	// and channel receives. Same shape every time: value, ok := someExpression

	// ---- 1. map lookup ----
	// ok tells you whether the key actually existed, vs the value just being the zero value
	fmt.Println("---- map comma-ok ----")
	ages := map[string]int{"alice": 30}
	age, ok := ages["alice"]
	fmt.Println("alice:", age, "found:", ok)
	age, ok = ages["bob"]
	fmt.Println("bob:", age, "found:", ok) // 0, false - key truly missing

	// ---- 2. type assertion on an interface value ----
	// "comma-ok" form never panics - it just tells you whether the assertion succeeded
	fmt.Println("---- type assertion comma-ok ----")
	var anything interface{} = "hello"
	str, ok := anything.(string)
	fmt.Println("as string:", str, "ok:", ok)
	num, ok := anything.(int)
	fmt.Println("as int:", num, "ok:", ok) // 0, false - wrong type, no panic

	// without comma-ok, a failed assertion panics: anything.(int) alone would crash
	// fmt.Println(anything.(int)) // <- panic: interface conversion

	// ---- type switch: the idiomatic way to handle "which type is this?" across many cases ----
	fmt.Println("---- type switch ----")
	describe(42)
	describe("go")
	describe(3.14)
	describe(true)
	describe(nil)

	// ---- 3. channel receive ----
	// ok is false only when the channel is CLOSED and drained - not just "nothing sent yet"
	fmt.Println("---- channel comma-ok ----")
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch) // closing lets receivers know no more values are coming

	for {
		v, ok := <-ch
		if !ok {
			fmt.Println("channel closed, no more values")
			break
		}
		fmt.Println("received:", v)
	}

	// ---- receiving from an already-closed, already-drained channel ----
	// keeps returning the zero value with ok=false forever - it never panics
	v, ok := <-ch
	fmt.Println("after drain:", v, "ok:", ok)

	// ---- comma-ok vs range over a channel ----
	// "for v := range ch" is the shorthand that automatically stops when a channel closes -
	// it's doing the same ok-check internally, just hidden from you
	fmt.Println("---- range over channel (hides the comma-ok check) ----")
	ch2 := make(chan string, 3)
	ch2 <- "a"
	ch2 <- "b"
	ch2 <- "c"
	close(ch2)
	for v := range ch2 {
		fmt.Println("range got:", v)
	}

	// ---- putting it together: a safe "lookup or default" helper using comma-ok ----
	fmt.Println("---- lookup-or-default helper ----")
	settings := map[string]string{"theme": "dark"}
	fmt.Println("theme:", getOrDefault(settings, "theme", "light"))
	fmt.Println("lang:", getOrDefault(settings, "lang", "en")) // key missing -> default used
}

func describe(v interface{}) {
	switch x := v.(type) {
	case int:
		fmt.Printf("int: %d\n", x)
	case string:
		fmt.Printf("string: %q\n", x)
	case float64:
		fmt.Printf("float64: %v\n", x)
	case nil:
		fmt.Println("nil value")
	default:
		fmt.Printf("unhandled type: %T\n", x)
	}
}

func getOrDefault(m map[string]string, key, def string) string {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}
