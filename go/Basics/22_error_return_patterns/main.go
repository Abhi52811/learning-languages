package main

import (
	"errors"
	"fmt"
)

func main() {
	// ---- pattern 1: the standard "guard clause" - check err immediately, return early ----
	// this is the dominant Go style: no nested try/catch, just flat, sequential checks
	fmt.Println("---- guard clause pattern ----")
	if err := processOrder(5, -1); err != nil {
		fmt.Println("order failed:", err)
	}
	if err := processOrder(5, 2); err != nil {
		fmt.Println("order failed:", err)
	} else {
		fmt.Println("order succeeded")
	}

	// ---- pattern 2: a chain of steps, each one bailing out on the first failure ----
	// this reads top-to-bottom like a script, instead of deeply nested conditionals
	fmt.Println("---- sequential pipeline pattern ----")
	if err := runPipeline(); err != nil {
		fmt.Println("pipeline failed:", err)
	}

	// ---- pattern 3: wrapping errors as they travel up through call layers ----
	// each layer adds its own context with %w, building a breadcrumb trail back to the root cause
	fmt.Println("---- wrapping error chain across layers ----")
	err := handleRequest(42)
	fmt.Println("top-level error:", err)
	fmt.Println("is ErrPermissionDenied:", errors.Is(err, ErrPermissionDenied))

	// unwrap the whole chain manually to see every layer
	fmt.Println("---- unwrapping the full chain ----")
	for e := err; e != nil; e = errors.Unwrap(e) {
		fmt.Println(" -", e)
	}

	// ---- pattern 4: custom error type with its own Unwrap(), for structured + chained errors ----
	fmt.Println("---- custom error implementing Unwrap ----")
	err = saveToDatabase()
	fmt.Println("db error:", err)
	var dbErr *DBError
	if errors.As(err, &dbErr) {
		fmt.Println("db error on table:", dbErr.Table)
	}
	fmt.Println("is ErrConnectionLost:", errors.Is(err, ErrConnectionLost))

	// ---- pattern 5: aggregating multiple independent errors into one ----
	// errors.Join combines several errors into a single error that Is/As can still inspect
	fmt.Println("---- errors.Join: combining multiple failures ----")
	err = validateForm("", -5, "bad-email")
	if err != nil {
		fmt.Println("form validation failed:")
		fmt.Println(err)
	}

	// ---- pattern 6: deliberately ignoring an error with _ ----
	// only do this when you are CERTAIN the failure mode is irrelevant - document why
	fmt.Println("---- deliberately ignored error ----")
	_ = alwaysSucceeds() // e.g. closing something already known to be closed

	// ---- pattern 7: converting a "can fail" function into a "must succeed or panic" one ----
	// useful at program startup for config that truly cannot be allowed to be wrong
	fmt.Println("---- must-succeed wrapper pattern ----")
	config := mustParseConfig("8080")
	fmt.Println("parsed port:", config)
}

func processOrder(id int, quantity int) error {
	if quantity <= 0 {
		return fmt.Errorf("order %d: quantity must be positive, got %d", id, quantity)
	}
	return nil
}

func step1() error {
	fmt.Println("running step 1")
	return nil
}

func step2() error {
	fmt.Println("running step 2")
	return errors.New("step 2 failed: disk full")
}

func step3() error {
	fmt.Println("running step 3") // never reached, step2 stops the pipeline
	return nil
}

func runPipeline() error {
	if err := step1(); err != nil {
		return fmt.Errorf("pipeline step1: %w", err)
	}
	if err := step2(); err != nil {
		return fmt.Errorf("pipeline step2: %w", err)
	}
	if err := step3(); err != nil {
		return fmt.Errorf("pipeline step3: %w", err)
	}
	return nil
}

var ErrPermissionDenied = errors.New("permission denied")

func checkPermission(userID int) error {
	if userID != 1 {
		return ErrPermissionDenied
	}
	return nil
}

func loadResource(userID int) error {
	if err := checkPermission(userID); err != nil {
		return fmt.Errorf("loadResource: %w", err)
	}
	return nil
}

func handleRequest(userID int) error {
	if err := loadResource(userID); err != nil {
		return fmt.Errorf("handleRequest: %w", err)
	}
	return nil
}

var ErrConnectionLost = errors.New("connection lost")

// DBError implements both Error() and Unwrap(), so errors.Is/As can see through it
type DBError struct {
	Table string
	Err   error
}

func (e *DBError) Error() string {
	return fmt.Sprintf("db error on table %q: %v", e.Table, e.Err)
}

func (e *DBError) Unwrap() error {
	return e.Err // exposes the wrapped error to errors.Is/As
}

func saveToDatabase() error {
	return &DBError{Table: "orders", Err: ErrConnectionLost}
}

func validateForm(name string, age int, email string) error {
	var errs []error
	if name == "" {
		errs = append(errs, errors.New("name is required"))
	}
	if age <= 0 {
		errs = append(errs, fmt.Errorf("age must be positive, got %d", age))
	}
	if email == "bad-email" {
		errs = append(errs, errors.New("email format is invalid"))
	}
	return errors.Join(errs...) // nil if errs is empty, otherwise one combined error
}

func alwaysSucceeds() error {
	return nil
}

// mustParseConfig panics instead of returning an error - only appropriate for
// unrecoverable startup failures, never for normal request-handling code paths
func mustParseConfig(port string) int {
	var p int
	_, err := fmt.Sscanf(port, "%d", &p)
	if err != nil {
		panic(fmt.Sprintf("invalid config: %v", err))
	}
	return p
}
