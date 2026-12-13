package main

import "fmt"

type Config struct {
	Port int
}

// returning a pointer to a LOCAL variable is completely safe in Go
// Go's escape analysis detects this and allocates "cfg" on the heap instead of the stack,
// so it survives after the function returns - no dangling pointer, unlike in C
func loadConfig() *Config {
	cfg := Config{Port: 8080} // looks like a local/stack variable...
	return &cfg               // ...but Go "escapes" it to the heap because we return its address
}

func main() {
	// ---- returning a pointer to a local variable: safe in Go ----
	fmt.Println("---- returning &localVariable is safe ----")
	cfg := loadConfig()
	fmt.Println("cfg.Port:", cfg.Port) // works fine, memory is still valid

	// ---- building and returning pointers from a loop: each iteration's variable is distinct ----
	fmt.Println("---- collecting pointers from a loop (Go 1.22+ semantics) ----")
	pointers := makePointers()
	for i, p := range pointers {
		fmt.Println("pointers[", i, "] ->", *p)
	}

	// ---- returning a pointer vs returning a value: when to choose which ----
	fmt.Println("---- pointer vs value return: guidance ----")
	fmt.Println("return a POINTER when: the data is large (avoid copying), or the caller")
	fmt.Println("  needs to mutate it, or 'not found' needs to be representable as nil")
	fmt.Println("return a VALUE when: the data is small, and the function just computes a result")

	// ---- a function returning (value, bool) is often clearer than returning a nilable pointer ----
	fmt.Println("---- alternative: (value, ok) instead of a pointer ----")
	if port, ok := lookupPort("web"); ok {
		fmt.Println("web port:", port)
	}
	if _, ok := lookupPort("unknown"); !ok {
		fmt.Println("no port found for 'unknown'")
	}
}

// in old languages without garbage collection, returning the address of a local
// variable would be a bug (a "dangling pointer") - Go's garbage collector keeps
// the variable alive as long as ANY pointer to it still exists, anywhere
func makePointers() []*int {
	var result []*int
	for i := 0; i < 3; i++ {
		result = append(result, &i) // Go 1.22+: each loop iteration gets its OWN "i"
	}
	return result
}

func lookupPort(service string) (int, bool) {
	ports := map[string]int{"web": 8080, "db": 5432}
	port, ok := ports[service]
	return port, ok
}
