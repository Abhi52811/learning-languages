package main

import (
	"errors"
	"fmt"
)

func main() {
	// ---- the error interface: just one method, Error() string ----
	// any type that implements Error() string satisfies the built-in "error" interface
	fmt.Println("---- basic error ----")
	err := doSomething(false)
	fmt.Println("err:", err)
	err = doSomething(true)
	if err != nil {
		fmt.Println("got error:", err)
	}

	// ---- errors.New vs fmt.Errorf ----
	// fmt.Errorf is like errors.New but lets you format a message (and wrap another error)
	fmt.Println("---- errors.New vs fmt.Errorf ----")
	e1 := errors.New("plain error")
	e2 := fmt.Errorf("something failed: code %d", 42)
	fmt.Println(e1)
	fmt.Println(e2)

	// ---- sentinel errors: predeclared error values you compare against with errors.Is ----
	fmt.Println("---- sentinel errors ----")
	_, err = findUser(3)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("handled: user not found")
	}

	// ---- wrapping errors with %w: preserves the original error for later inspection ----
	// a wrapped error prints with context, but errors.Is/As can still "see through" it
	fmt.Println("---- wrapping with %w ----")
	wrapped := fmt.Errorf("fetching user 3: %w", ErrNotFound)
	fmt.Println(wrapped)
	fmt.Println("is ErrNotFound:", errors.Is(wrapped, ErrNotFound))
	fmt.Println("unwrapped:", errors.Unwrap(wrapped))

	// ---- custom error types: implement Error() to carry structured data, not just a string ----
	fmt.Println("---- custom error types ----")
	var valErr *ValidationError
	err = validateAge(-5)
	fmt.Println(err)
	if errors.As(err, &valErr) {
		fmt.Println("field:", valErr.Field, "reason:", valErr.Reason)
	}

	// ==== DEFER ====

	// ---- defer runs AFTER the surrounding function returns, in LIFO order ----
	// "last deferred, first run" - like a stack
	fmt.Println("---- defer order (LIFO) ----")
	deferOrderDemo()

	// ---- classic use: resource cleanup right next to the acquisition ----
	// guarantees cleanup runs even if the function returns early or panics
	fmt.Println("---- defer for cleanup ----")
	useResource()

	// ---- gotcha: defer evaluates its ARGUMENTS immediately, but runs the call later ----
	fmt.Println("---- defer arguments evaluated immediately ----")
	deferArgGotcha()

	// ---- gotcha: deferring inside a loop - all defers pile up until the function returns ----
	// this can be a memory/resource problem if the loop is large - prefer a helper function
	// per iteration so each defer runs at the end of that inner function, not the outer one
	fmt.Println("---- defer inside a loop ----")
	deferInLoop()

	// ---- panic and recover: Go's (rarely used) escape hatch for truly exceptional situations ----
	// recover() only works inside a deferred function, and only stops a panic in the SAME goroutine
	fmt.Println("---- panic and recover ----")
	safeCall()
	fmt.Println("program continues normally after a recovered panic")
}

func doSomething(fail bool) error {
	if fail {
		return errors.New("doSomething failed")
	}
	return nil
}

var ErrNotFound = errors.New("user not found")

func findUser(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "alice", nil
}

// ValidationError is a custom error type carrying structured fields, not just a message
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Reason)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Reason: "must not be negative"}
	}
	return nil
}

func deferOrderDemo() {
	fmt.Println("function start")
	defer fmt.Println("deferred 1")
	defer fmt.Println("deferred 2")
	defer fmt.Println("deferred 3")
	fmt.Println("function end")
	// output order: function start, function end, deferred 3, deferred 2, deferred 1
}

func useResource() {
	fmt.Println("opening resource")
	defer fmt.Println("closing resource") // guaranteed to run, even on early return below

	ok := false
	if !ok {
		fmt.Println("returning early")
		return // defer still fires after this
	}
	fmt.Println("using resource") // unreachable here, just for illustration
}

func deferArgGotcha() {
	n := 1
	defer fmt.Println("deferred saw n =", n) // n is captured NOW, as 1
	n = 100
	fmt.Println("n changed to", n)
	// deferred call still prints 1, not 100 - arguments are evaluated at defer-time
}

func deferInLoop() {
	for i := 0; i < 3; i++ {
		processItem(i)
	}
}

func processItem(i int) {
	defer fmt.Println("done processing item", i) // runs at the end of THIS call, not after the loop
	fmt.Println("processing item", i)
}

func safeCall() {
	defer func() {
		// recover() stops a panic from crashing the program, returning the panic value
		if r := recover(); r != nil {
			fmt.Println("recovered from panic:", r)
		}
	}()
	riskyOperation()
	fmt.Println("this line never runs - panic happened above")
}

func riskyOperation() {
	panic("something went seriously wrong")
}
