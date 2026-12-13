package main

import (
	"fmt"
	"time"
)

// close(): Signals that no more values will be sent on a channel
// Receivers can detect when channel is closed
// for-range: Loop until channel closes

func main() {
	// === EXAMPLE 1: Closing a channel ===

	fmt.Println("--- Closing Channel ---")
	ch := make(chan int)

	go func() {
		// Send 3 numbers then close
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		close(ch) // No more values coming
		fmt.Println("Goroutine: closed channel")
	}()

	// Receive with ok flag to detect close
	for {
		val, ok := <-ch // ok = false when channel closed
		if !ok {
			fmt.Println("Main: channel closed")
			break
		}
		fmt.Println("Main received:", val)
	}

	// === EXAMPLE 2: for-range on channel (cleaner!) ===

	fmt.Println("\n--- For-Range on Channel ---")
	ch2 := make(chan string)

	go func() {
		names := []string{"Alice", "Bob", "Carol"}
		for _, name := range names {
			ch2 <- name
		}
		close(ch2) // Signal done
	}()

	// for-range automatically stops when channel closes!
	for name := range ch2 {
		fmt.Println("Got:", name)
	}
	fmt.Println("Done!")

	// === EXAMPLE 3: DON'T send on closed channel ===

	fmt.Println("\n--- Closed Channel Behavior ---")
	ch3 := make(chan int, 1)
	ch3 <- 42
	close(ch3)

	// Can receive from closed channel
	val, ok := <-ch3
	fmt.Printf("Received: %v, ok: %v\n", val, ok) // 42, true

	val, ok = <-ch3
	fmt.Printf("Received: %v, ok: %v\n", val, ok) // 0, false (default value)

	// ❌ DON'T DO THIS - panic!
	// close(ch3)  // ❌ Panic: close of closed channel
	// ch3 <- 100  // ❌ Panic: send on closed channel

	// === EXAMPLE 4: Detecting channel close with select ===

	fmt.Println("\n--- Select Detects Close ---")
	data := make(chan int)
	done := make(chan bool)

	go func() {
		for i := 1; i <= 3; i++ {
			data <- i
			time.Sleep(50 * time.Millisecond)
		}
		close(data)
		done <- true
	}()

	for {
		select {
		case val, ok := <-data:
			if !ok { // Channel closed
				fmt.Println("Data channel closed")
				continue
			}
			fmt.Println("Got:", val)
		case <-done:
			fmt.Println("All done!")
			goto example5 // Skip to next example instead of return
		}
	}

example5:

	// === EXAMPLE 5: Multiple senders, one closer ===

	fmt.Println("\n--- Multiple Senders Pattern ---")
	// Multiple goroutines send, one coordinator closes
	results := make(chan int)
	done2 := make(chan struct{})

	// 3 worker goroutines
	for w := 1; w <= 3; w++ {
		go func(worker int) {
			for job := 1; job <= 2; job++ {
				results <- worker*10 + job
				time.Sleep(50 * time.Millisecond)
			}
		}(w)
	}

	// Wait for all results
	go func() {
		count := 0
		for result := range results {
			count++
			fmt.Println("Result:", result)
			if count == 6 { // 3 workers * 2 jobs
				close(results)
				done2 <- struct{}{} // struct{} = no data, just signal
			}
		}
	}()

	<-done2

	// === EXAMPLE 6: Broadcasting (close signals multiple receivers) ===

	fmt.Println("\n--- Broadcasting with Close ---")
	start := make(chan struct{})
	finished := make([]<-chan struct{}, 3)

	// Create 3 "ready" channels for 3 goroutines
	for i := 0; i < 3; i++ {
		ready := make(chan struct{})
		finished[i] = ready

		go func(id int, done <-chan struct{}) {
			<-start // Wait for broadcast (channel close)
			fmt.Printf("Goroutine %d: started\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Goroutine %d: finished\n", id)
		}(i, ready)
	}

	fmt.Println("Main: signaling start...")
	close(start) // Close broadcasts to all goroutines waiting on it!

	// Wait for all to finish (not ideal, just for demo)
	time.Sleep(200 * time.Millisecond)

	// === EXAMPLE 7: Producer/Consumer with close ===

	fmt.Println("\n--- Producer/Consumer ===")
	items := make(chan int)
	done3 := make(chan struct{})

	// Producer: generates items
	go func() {
		for i := 1; i <= 5; i++ {
			fmt.Printf("Producer: sending %d\n", i)
			items <- i
			time.Sleep(50 * time.Millisecond)
		}
		close(items) // Producer signals done
		fmt.Println("Producer: finished")
	}()

	// Consumer: processes items
	go func() {
		for item := range items { // Stops when items closes
			fmt.Printf("Consumer: got %d\n", item)
		}
		fmt.Println("Consumer: finished")
		done3 <- struct{}{}
	}()

	<-done3
}
