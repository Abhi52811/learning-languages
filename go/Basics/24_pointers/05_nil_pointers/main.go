package main

import "fmt"

type User struct {
	Name string
}

func findUser(id int) *User {
	if id == 1 {
		return &User{Name: "alice"}
	}
	return nil // no user found - a nil pointer, not an error
}

func main() {
	// ---- the zero value of ANY pointer type is nil ----
	fmt.Println("---- nil is the zero value ----")
	var p *int
	fmt.Println("p:", p, "p == nil:", p == nil)

	// ---- dereferencing a nil pointer PANICS - this is the main danger ----
	fmt.Println("---- dereferencing nil panics (demonstrated safely with recover) ----")
	safelyDereferenceNil()

	// ---- the standard defensive pattern: check for nil BEFORE dereferencing ----
	fmt.Println("---- the standard nil check ----")
	user := findUser(2) // returns nil, no user with id 2
	if user == nil {
		fmt.Println("no user found, skipping")
	} else {
		fmt.Println("found user:", user.Name)
	}

	user = findUser(1) // returns a real pointer
	if user == nil {
		fmt.Println("no user found, skipping")
	} else {
		fmt.Println("found user:", user.Name)
	}

	// ---- nil pointers inside structs: a struct field that is a pointer also starts nil ----
	fmt.Println("---- nil pointer struct field ----")
	type Profile struct {
		Bio *string
	}
	profile := Profile{} // Bio is nil, no string assigned
	if profile.Bio == nil {
		fmt.Println("profile has no bio yet")
	}
	bio := "Go enthusiast"
	profile.Bio = &bio
	fmt.Println("profile bio:", *profile.Bio)

	// ---- comparing a pointer to nil is the ONLY safe way to check "is this empty?" ----
	// you cannot call methods or access fields on a nil pointer without checking first
	// (unless the method itself is specifically written to handle a nil receiver, which is rare)
	fmt.Println("---- summary ----")
	fmt.Println("always check `if ptr == nil` before dereferencing a pointer that might not have been set")
}

func safelyDereferenceNil() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from panic:", r)
		}
	}()

	var p *int
	fmt.Println("about to dereference a nil pointer...")
	fmt.Println(*p) // this line panics: "invalid memory address or nil pointer dereference"
}
