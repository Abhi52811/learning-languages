package main

import (
	"fmt"
	"sync"
	"time"
)

// WaitGroup: Synchronization primitive to wait for multiple goroutines
// Better than manually using channels!
// Think of it like: "Start N tasks, wait for all N to finish"

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Mark this goroutine as finished when function ends

	fmt.Printf("Worker %d: starting\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond) // Simulate work
	fmt.Printf("Worker %d: finished\n", id)
}

func main() {
	// === EXAMPLE 1: WaitGroup Basics ===

	// WaitGroup tracks how many goroutines we started
	var wg sync.WaitGroup

	// Tell WaitGroup: 3 goroutines will run
	// This is the counter: wg.Add(3)
	wg.Add(3)

	// Start 3 goroutines
	// each iteration starts a new worker goroutine
	for i := 1; i <= 3; i++ {
		// Pass &wg (address of WaitGroup) so goroutine can tell it when done
		go worker(i, &wg)
	}

	// Wait here for all 3 goroutines to call wg.Done()
	// wg.Wait() blocks until counter reaches 0
	// Each wg.Done() decreases counter by 1
	// When all workers call Done(), counter = 0, Wait() unblocks
	wg.Wait()
	fmt.Println("All workers finished!")

	// === EXAMPLE 2: Mistake - passing wg by value ===

	// WRONG - passing wg directly (copy)
	var wg2 sync.WaitGroup
	wg2.Add(2)

	// ❌ BAD: go worker2(1, wg2) // Passes copy, not original!
	// Worker increments the COPY, not the original
	// Wait() checks the original (never reaches 0)

	// ✅ GOOD: Pass pointer &wg2
	go func(id int, wg *sync.WaitGroup) {
		defer wg.Done()
		fmt.Printf("Worker A%d: working\n", id)
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Worker A%d: done\n", id)
	}(1, &wg2)

	go func(id int, wg *sync.WaitGroup) {
		defer wg.Done()
		fmt.Printf("Worker B%d: working\n", id)
		time.Sleep(200 * time.Millisecond)
		fmt.Printf("Worker B%d: done\n", id)
	}(2, &wg2)

	wg2.Wait()
	fmt.Println("Example 2 finished!")

	// === EXAMPLE 3: Comparing with channels ===

	// CHANNEL WAY (from main.go) - manual:
	done := make(chan int)
	for i := 1; i <= 3; i++ {
		go func(id int, ch chan int) {
			time.Sleep(50 * time.Millisecond)
			ch <- id
		}(i, done)
	}
	for i := 0; i < 3; i++ {
		<-done // Manually receive 3 times
	}
	fmt.Println("Channel way finished!")

	// WAITGROUP WAY - cleaner:
	var wg3 sync.WaitGroup
	wg3.Add(3)
	for i := 1; i <= 3; i++ {
		go func(id int, wg *sync.WaitGroup) {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond)
		}(i, &wg3)
	}
	wg3.Wait() // Just wait, no channel management
	fmt.Println("WaitGroup way finished!")

	// WaitGroup is simpler when you just want to wait for all to finish
	// Channels are better when goroutines need to send back results
}
