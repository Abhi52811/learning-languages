package main

import (
	"errors"
	"fmt"
)

// ErrNotFound is a sentinel error that callers can compare against.
var ErrNotFound = errors.New("not found")

// ValidationError is a custom error type that carries extra data.
type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return "invalid field: " + e.Field
}

func findUser(id int) error {
	if id != 1 {
		return fmt.Errorf("findUser(%d): %w", id, ErrNotFound)
	}
	return nil
}

func validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name"}
	}
	return nil
}

func handle(name string, id int) error {
	if err := validate(name); err != nil {
		return fmt.Errorf("handle: %w", err)
	}
	if err := findUser(id); err != nil {
		return fmt.Errorf("handle: %w", err)
	}
	return nil
}

func main() {
	fmt.Println("---- wrap with %w and check with errors.Is ----")
	err := findUser(7)
	fmt.Println(err)
	fmt.Println("is not found:", errors.Is(err, ErrNotFound))

	fmt.Println("---- unwrap one level ----")
	fmt.Println("unwrapped:", errors.Unwrap(err))

	fmt.Println("---- custom error with errors.As ----")
	err2 := handle("", 1)
	fmt.Println(err2)
	var ve *ValidationError
	if errors.As(err2, &ve) {
		fmt.Println("field that failed:", ve.Field)
	}

	fmt.Println("---- success returns nil ----")
	fmt.Println("handle ok:", handle("Ann", 1) == nil)
}
