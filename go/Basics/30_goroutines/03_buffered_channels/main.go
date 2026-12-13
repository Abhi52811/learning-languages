package main

import (
	"fmt"
	"time"
)

// Buffered channels: Can hold N messages without receiver ready
// Unbuffered: 0 capacity (sender waits for receiver)
// Buffered: N capacity (can queue N messages before blocking)

func main() {
	// === EXAMPLE 1: Unbuffered vs Buffered ===

	fmt.Println("--- Unbuffered Channel ---")
	// Unbuffered: make(chan int) - capacity 0
	ch1 := make(chan int)

	// This would block forever! No receiver ready
	// go func() {
	//     ch1 <- 42  // Blocks here - no receiver!
	// }()
	// <-ch1  // We're not in goroutine, so sender waits

	// Instead, do it correctly with goroutine:
	go func() {
		ch1 <- 42 // Goroutine sends
	}()
	fmt.Println("Received:", <-ch1) // Main receives (they sync up)

	// === EXAMPLE 2: Buffered channel - capacity 3 ===

	fmt.Println("\n--- Buffered Channel (capacity 3) ---")
	// make(chan int, 3) - can hold 3 integers without receiver
	ch2 := make(chan int, 3)

	// Send 3 messages - no receiver needed yet!
	// They queue up in the buffer
	ch2 <- 10
	fmt.Println("Sent 10 (buffer has 1 message)")

	ch2 <- 20
	fmt.Println("Sent 20 (buffer has 2 messages)")

	ch2 <- 30
	fmt.Println("Sent 30 (buffer has 3 messages)")

	// Buffer is FULL - next send would block!
	// ch2 <- 40  // ❌ Would block here!

	// Now receive 3 messages (buffer drains)
	fmt.Println("Received:", <-ch2) // 10
	fmt.Println("Received:", <-ch2) // 20
	fmt.Println("Received:", <-ch2) // 30

	// === EXAMPLE 3: Practical use - producer/consumer ===

	fmt.Println("\n--- Producer/Consumer Pattern ---")
	messages := make(chan string, 2) // Buffer holds 2 messages

	// Producer: sends messages without waiting for receiver
	go func() {
		fmt.Println("Producer: sending message 1")
		messages <- "Hello"
		fmt.Println("Producer: sending message 2")
		messages <- "World"
		fmt.Println("Producer: sending message 3")
		messages <- "Done"
		// If buffer was 2, message 3 would block until consumer receives
	}()

	time.Sleep(100 * time.Millisecond) // Let producer run first

	// Consumer: receives messages (producer already sent them!)
	fmt.Println("Consumer: receiving...")
	fmt.Println("Got:", <-messages) // Hello (was in buffer)
	fmt.Println("Got:", <-messages) // World (was in buffer)
	fmt.Println("Got:", <-messages) // Done (producer sent it now)

	// === EXAMPLE 4: len() and cap() on buffered channels ===

	fmt.Println("\n--- Channel Capacity and Length ---")
	ch3 := make(chan int, 5)

	// Send 2 messages
	ch3 <- 100
	ch3 <- 200

	// len(ch3) = how many messages in buffer
	// cap(ch3) = max capacity
	fmt.Printf("Channel: len=%d, cap=%d\n", len(ch3), cap(ch3))

	// Receive 1 message
	<-ch3

	fmt.Printf("After receive: len=%d, cap=%d\n", len(ch3), cap(ch3))

	// === EXAMPLE 5: Buffering speeds things up ===

	fmt.Println("\n--- Speed Comparison ---")

	// Unbuffered: receiver must be ready immediately
	start := time.Now()
	ch4 := make(chan int) // Unbuffered
	go func() {
		for i := 1; i <= 100; i++ {
			ch4 <- i // Must wait for receiver each time!
		}
	}()
	for i := 1; i <= 100; i++ {
		<-ch4
	}
	fmt.Printf("Unbuffered time: %v\n", time.Since(start))

	// Buffered: sender can send multiple messages at once
	start = time.Now()
	ch5 := make(chan int, 10) // Buffered
	go func() {
		for i := 1; i <= 100; i++ {
			ch5 <- i // Can send without waiting (up to 10)
		}
	}()
	for i := 1; i <= 100; i++ {
		<-ch5
	}
	fmt.Printf("Buffered time: %v\n", time.Since(start))
}
