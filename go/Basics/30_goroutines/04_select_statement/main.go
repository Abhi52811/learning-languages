package main

import (
	"fmt"
	"time"
)

// Select: Listen to multiple channels at once
// Like switch but for channels - wait for first ready channel
// Think: "Whichever channel is ready first, I'll handle it"

func main() {
	// === EXAMPLE 1: Basic select - choose between 2 channels ===

	fmt.Println("--- Basic Select ---")
	ch1 := make(chan string)
	ch2 := make(chan string)

	// Start 2 goroutines that send at different times
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "one"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "two"
	}()

	// Select: wait for FIRST channel to send
	// Whichever case becomes ready first executes
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received from ch1:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received from ch2:", msg2)
		}
	}

	// === EXAMPLE 2: Select with timeout using time.After ===

	fmt.Println("\n--- Select with Timeout ---")
	result := make(chan string)

	// Start a slow goroutine
	go func() {
		time.Sleep(2 * time.Second) // Takes 2 seconds
		result <- "data"
	}()

	// Select: wait for result OR timeout (whichever comes first)
	select {
	case res := <-result:
		fmt.Println("Got result:", res)
	case timeout := <-time.After(1 * time.Second): // Timeout after 1 second
		fmt.Println("Timeout! Goroutine took too long", timeout)
	}

	// === EXAMPLE 3: Select with default case ===

	fmt.Println("\n--- Select with Default ---")
	ch3 := make(chan string)

	// No goroutine sending to ch3, so ch3 is empty
	select {
	case msg := <-ch3:
		fmt.Println("Received:", msg)
	default: // Executes if no case is ready
		fmt.Println("ch3 is not ready, using default")
	}

	// Default prevents select from blocking!

	// === EXAMPLE 4: Sending on multiple channels ===

	fmt.Println("\n--- Select for Sending ---")
	response := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("Main: I'm ready to receive")
		msg := <-response
		fmt.Println("Main got:", msg)
	}()

	select {
	case response <- "Hello from select":
		fmt.Println("Select: sent message to response")
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Select: timeout, nobody was ready")
	}

	time.Sleep(200 * time.Millisecond)

	// === EXAMPLE 5: Multiple goroutines with select ===

	fmt.Println("\n--- Multiple Workers with Select ---")
	worker1 := make(chan string)
	worker2 := make(chan string)
	worker3 := make(chan string)

	// 3 goroutines finishing at different times
	go func() {
		time.Sleep(100 * time.Millisecond)
		worker1 <- "Worker1 done"
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		worker2 <- "Worker2 done"
	}()

	go func() {
		time.Sleep(150 * time.Millisecond)
		worker3 <- "Worker3 done"
	}()

	// Receive from whichever finishes first
	for i := 0; i < 3; i++ {
		select {
		case msg := <-worker1:
			fmt.Println(msg)
		case msg := <-worker2:
			fmt.Println(msg)
		case msg := <-worker3:
			fmt.Println(msg)
		}
	}

	// === EXAMPLE 6: Practical example - multiplexing ===

	fmt.Println("\n--- Multiplexing (Real-World Use) ---")
	// Simulate multiple data sources (APIs, databases, etc)
	apiResponse := make(chan string)
	dbResponse := make(chan string)
	cacheResponse := make(chan string)

	// Try to get data from multiple sources in parallel
	go func() {
		time.Sleep(200 * time.Millisecond)
		apiResponse <- "Data from API"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		cacheResponse <- "Data from Cache"
	}()

	go func() {
		time.Sleep(150 * time.Millisecond)
		dbResponse <- "Data from Database"
	}()

	// Use whichever responds first (fastest source wins!)
	select {
	case data := <-apiResponse:
		fmt.Println("Using API:", data)
	case data := <-dbResponse:
		fmt.Println("Using Database:", data)
	case data := <-cacheResponse:
		fmt.Println("Using Cache:", data)
	case <-time.After(300 * time.Millisecond):
		fmt.Println("All sources too slow!")
	}

	// === EXAMPLE 7: Select in a loop for fan-in pattern ===

	fmt.Println("\n--- Fan-In Pattern ---")
	// Combine multiple channels into one
	ch4 := make(chan string)
	ch5 := make(chan string)
	merged := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch4 <- "from ch4"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch5 <- "from ch5"
	}()

	// Fan-in: collect messages from both channels
	go func() { // ← Run in background
		for { // ← Forever loop
			select { // ← Listen to channels
			case msg := <-ch4:
				merged <- msg
			case msg := <-ch5:
				merged <- msg
			}
		}
	}()

	// Read merged messages
	fmt.Println("Merged:", <-merged)
	fmt.Println("Merged:", <-merged)
}
