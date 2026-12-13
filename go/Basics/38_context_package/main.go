package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Unexported type: other packages cannot build the same key, so values cannot collide.
type requestKey struct{}

// slowTask finishes after d, or early when ctx is cancelled or times out.
func slowTask(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// worker loops until ctx is done, then reports why it stopped.
func worker(ctx context.Context, id int, out chan<- string) {
	for {
		select {
		case <-ctx.Done():
			out <- fmt.Sprintf("worker %d stopped: %v", id, ctx.Err())
			return
		// Wake up every 10ms to check ctx again.
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func main() {
	// 1. WithCancel: stop work on demand.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Cancel from a separate goroutine after 20ms.
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	// Returns context.Canceled once cancel() runs (about 20ms).
	err := slowTask(ctx, time.Second)
	fmt.Println("cancel:", err, errors.Is(err, context.Canceled))

	// 2. WithTimeout: stop work after a deadline.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	err = slowTask(ctx2, time.Second)
	fmt.Println("timeout:", err, errors.Is(err, context.DeadlineExceeded))

	// 3. Work that finishes before the deadline returns nil.
	ctx3, cancel3 := context.WithTimeout(context.Background(), time.Second)
	defer cancel3()
	// Deadline reports the expiry time and whether one is set.
	_, hasDeadline := ctx3.Deadline()
	err = slowTask(ctx3, 10*time.Millisecond)
	fmt.Println("in time:", err, "has deadline:", hasDeadline)

	// 4. A goroutine that watches ctx exits when it is cancelled.
	ctx4, cancel4 := context.WithCancel(context.Background())
	// Unbuffered: the worker blocks on send until main receives.
	out := make(chan string)
	go worker(ctx4, 1, out)
	cancel4()
	fmt.Println(<-out)

	// 5. WithValue carries request-scoped data; use a private key type.
	ctx5 := context.WithValue(context.Background(), requestKey{}, "req-42")
	// The comma-ok assertion avoids a panic if the value is missing or not a string.
	id, ok := ctx5.Value(requestKey{}).(string)
	fmt.Println("request id:", id, ok)
}
