package main

import "fmt"

// basic struct: a named collection of fields, like a lightweight class with no methods required
type Person struct {
	Name string
	Age  int
}

func main() {
	// ---- struct literal, fields set by name (order doesn't matter this way) ----
	fmt.Println("---- struct literal ----")
	p1 := Person{Name: "Alice", Age: 30}
	fmt.Println(p1)

	// ---- struct literal, fields set by position (order MUST match the struct definition) ----
	fmt.Println("---- positional literal (fragile - avoid for structs with many fields) ----")
	p2 := Person{"Bob", 25}
	fmt.Println(p2)

	// ---- zero value of a struct: every field gets ITS OWN zero value ----
	fmt.Println("---- zero value struct ----")
	var p3 Person
	fmt.Println(p3) // {"" 0}

	// ---- accessing and modifying fields with dot notation ----
	fmt.Println("---- field access ----")
	p3.Name = "Carol"
	p3.Age = 40
	fmt.Println(p3)

	// ---- structs are COMPARABLE with == if all their fields are comparable ----
	// slices, maps, and funcs inside a struct would make it NOT comparable
	fmt.Println("---- struct equality ----")
	a := Person{Name: "Dave", Age: 50}
	b := Person{Name: "Dave", Age: 50}
	c := Person{Name: "Dave", Age: 51}
	fmt.Println("a == b:", a == b) // true - same field values
	fmt.Println("a == c:", a == c) // false - Age differs

	// ==== NESTED / COMPOSITE STRUCTS ====

	// ---- a struct field can itself be another struct ----
	fmt.Println("---- nested struct ----")
	type Address struct {
		City string
		Zip  string
	}
	type Employee struct {
		Name    string
		Address Address // named field, explicit type
	}
	e := Employee{
		Name:    "Eve",
		Address: Address{City: "Metropolis", Zip: "10001"},
	}
	fmt.Println(e)
	fmt.Println("city:", e.Address.City) // chain through the nested struct

	// ---- embedded struct (anonymous field): "composition" - Go's alternative to inheritance ----
	// no field name is given, just the type - its fields get "promoted" to the outer struct
	fmt.Println("---- embedded struct (composition) ----")
	type Base struct {
		ID int
	}
	type Extended struct {
		Base    // embedded: no field name, just the type
		Comment string
	}
	ext := Extended{Base: Base{ID: 1}, Comment: "hello"}
	fmt.Println("ext.ID (promoted field, no need for ext.Base.ID):", ext.ID)
	fmt.Println("ext.Base.ID (also works, fully explicit):", ext.Base.ID)
	fmt.Println("ext.Comment:", ext.Comment)

	// ---- embedding also promotes METHODS, not just fields ----
	fmt.Println("---- embedding promotes methods too ----")
	animal := Dog{Animal: Animal{Name: "Rex"}}
	animal.Speak() // Speak is defined on Animal, but callable directly on Dog

	// ---- struct with slice and map fields: the zero value for those is nil ----
	fmt.Println("---- struct containing slice/map fields ----")
	var t Team
	fmt.Println("t.Members == nil:", t.Members == nil)
	fmt.Println("t.Scores == nil:", t.Scores == nil)
	t.Members = append(t.Members, "first") // append works fine even on a nil slice
	fmt.Println("after append:", t.Members)

	// ---- anonymous structs: a one-off struct TYPE with no name, for throwaway data ----
	fmt.Println("---- anonymous struct ----")
	point := struct {
		X, Y int
	}{X: 1, Y: 2}
	fmt.Println(point)

	// ---- struct tags: metadata strings attached to fields, read via reflection ----
	// most commonly used by encoding/json to control how fields are (de)serialized
	fmt.Println("---- struct tags (seen when encoding/decoding, e.g. JSON) ----")
	type Config struct {
		Port int    `json:"port"`
		Host string `json:"host"`
	}
	cfg := Config{Port: 8080, Host: "localhost"}
	fmt.Println(cfg) // the tags don't affect normal printing, only tools that read them (like json.Marshal)

	// ---- pointer to a struct holding a slice: mutating through methods still reaches the original ----
	fmt.Println("---- struct with slice field, modified via pointer method ----")
	roster := &Team{Name: "Gophers"}
	roster.AddMember("Finn")
	roster.AddMember("Jake")
	fmt.Println(roster.Members)
}

type Animal struct {
	Name string
}

func (a Animal) Speak() {
	fmt.Println(a.Name, "makes a sound")
}

// Dog embeds Animal, so Dog automatically gets Animal's Speak() method too
type Dog struct {
	Animal
}

type Team struct {
	Name    string
	Members []string
	Scores  map[string]int
}

func (t *Team) AddMember(name string) {
	t.Members = append(t.Members, name)
}
