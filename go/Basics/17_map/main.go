package main

import (
	"fmt"
	"sort"
)

func main() {
	// ---- map literal: key type -> value type, like a JS object / Python dict ----
	fmt.Println("---- map literal ----")
	ages := map[string]int{"alice": 30, "bob": 25}
	fmt.Println(ages)

	// ---- zero value of a map is nil, NOT an empty map ----
	// reading from a nil map is safe (returns the zero value), but WRITING to it panics
	fmt.Println("---- nil map ----")
	var nilMap map[string]int
	fmt.Println("nilMap == nil:", nilMap == nil, "len:", len(nilMap))
	fmt.Println("read from nil map:", nilMap["missing"]) // 0, no panic

	// ---- make(): the usual way to get a ready-to-write map ----
	fmt.Println("---- make(map[K]V) ----")
	scores := make(map[string]int)
	scores["go"] = 100
	scores["python"] = 95
	fmt.Println(scores)

	// ---- comma-ok idiom: distinguish "missing key" from "value is the zero value" ----
	// ages["carol"] alone would silently return 0 - indistinguishable from a real 0
	fmt.Println("---- comma-ok lookup ----")
	val, ok := ages["alice"]
	fmt.Println("alice:", val, "found:", ok)
	val, ok = ages["carol"]
	fmt.Println("carol:", val, "found:", ok)

	// ---- delete(): removes a key; a no-op if the key doesn't exist ----
	fmt.Println("---- delete ----")
	delete(ages, "bob")
	fmt.Println(ages)
	delete(ages, "doesnotexist") // safe, no panic
	fmt.Println(ages)

	// ---- iteration order is intentionally randomized every run ----
	// Go does this on purpose so you don't accidentally depend on a fake "order"
	fmt.Println("---- map iteration is unordered ----")
	fruits := map[string]int{"apple": 1, "banana": 2, "cherry": 3}
	for k, v := range fruits {
		fmt.Printf("%s: %d\n", k, v)
	}

	// to print deterministically, sort the keys yourself
	keys := make([]string, 0, len(fruits))
	for k := range fruits {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("---- sorted keys for deterministic output ----")
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, fruits[k])
	}

	// ==== ADVANCED ====

	// ---- maps are reference types: assigning/passing shares the SAME underlying data ----
	// unlike slices there's no separate "header with its own cap" nuance - just a shared map
	fmt.Println("---- maps share underlying data ----")
	original := map[string]int{"x": 1}
	fmt.Println("original:", original)
	shared := original
	shared["x"] = 999
	fmt.Println("original also changed:", original)
	fmt.Println("shared also changed:", shared)

	// ---- map values that are structs are NOT addressable: can't do m["k"].Field = x ----
	// the map returns a copy of the struct on read, so you must re-assign the whole value
	type Point struct{ X, Y int }
	fmt.Println("---- struct values aren't addressable in maps ----")
	points := map[string]Point{"origin": {0, 0}}
	// points["origin"].X = 5 // <- compile error: cannot assign to struct field in map
	fmt.Println("original points:", points)
	p := points["origin"]
	p.X = 5
	points["origin"] = p // write the modified copy back
	fmt.Println("changed points:", points)

	// ---- fix: use pointer values, or a slice/array value, to mutate in place ----
	fmt.Println("---- pointer values ARE addressable ----")
	pointerPoints := map[string]*Point{"origin": {0, 0}}
	pointerPoints["origin"].X = 5 // works: dereferences the pointer automatically
	fmt.Println(*pointerPoints["origin"])

	// ---- map of slices: a common pattern for "group by" style data ----
	fmt.Println("---- map with slice values (grouping) ----")
	groups := make(map[string][]string)
	words := []string{"ant", "bee", "cat", "ape", "bat"}
	for _, w := range words {
		first := string(w[0])
		groups[first] = append(groups[first], w) // append to a nil slice works fine
	}
	fmt.Println("groups:", groups)
	groupKeys := make([]string, 0, len(groups))
	for k := range groups {
		groupKeys = append(groupKeys, k)
	}
	fmt.Println("group keys before sorting:", groupKeys)
	sort.Strings(groupKeys)
	fmt.Println("group keys after sorting:", groupKeys)
	for _, k := range groupKeys {
		fmt.Println(k, "->", groups[k])
	}

	// ---- nested maps: map of maps for multi-level lookups ----
	fmt.Println("---- nested maps ----")
	matrix := map[string]map[string]int{
		"row1": {"col1": 1, "col2": 2},
		"row2": {"col1": 3, "col2": 4},
	}
	fmt.Println(matrix["row1"]["col2"])
	// reading a missing outer key gives a nil inner map, safe to read but not to write
	fmt.Println("missing row read:", matrix["row3"]["col1"]) // 0, no panic
	// matrix["row3"]["col1"] = 1 // <- would panic: assignment to entry in nil map

	// ---- struct as a map key: any comparable type works, not just strings/ints ----
	// slices, maps, and funcs are NOT comparable, so they can't be keys
	fmt.Println("---- struct keys ----")
	type Coord struct{ X, Y int }
	visited := map[Coord]bool{}
	visited[Coord{0, 0}] = true
	visited[Coord{1, 1}] = true
	fmt.Println("visited (1,1):", visited[Coord{1, 1}])
	fmt.Println("visited (2,2):", visited[Coord{2, 2}]) // false, zero value

	// ---- maps are never directly comparable with == (except to nil) ----
	// fmt.Println(ages == scores) // <- compile error
	// to compare maps for equality, you must compare lengths + every key/value manually
	fmt.Println("---- comparing maps manually ----")
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"x": 1, "y": 2}
	fmt.Println("equal:", mapsEqual(a, b))
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}
