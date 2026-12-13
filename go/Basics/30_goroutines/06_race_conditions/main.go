package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Use this: go run -race main.go

// Race condition: Multiple goroutines access same data without synchronization
// Result: Unpredictable behavior, data corruption, wrong output
// Solution: Use channels, mutexes, or atomic operations

func main() {
	// === EXAMPLE 1: Classic race condition ===

	fmt.Println("--- Race Condition Example ---")
	var counter int
	var wg sync.WaitGroup

	// 100 goroutines increment counter simultaneously
	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			counter++ // ❌ NOT SAFE - multiple goroutines accessing at once!
		}()
	}

	wg.Wait()
	fmt.Printf("Counter value: %d (expected 100)\n", counter)
	// Output often less than 100! This is the race condition.
	// WHY? counter++ is not atomic:
	// 1. Read current value
	// 2. Add 1
	// 3. Write back
	// Two goroutines might do this simultaneously, losing increments!

	// === EXAMPLE 2: Race condition with map ===

	fmt.Println("\n--- Race Condition with Map ---")
	// data := make(map[string]int)
	// var wg2 sync.WaitGroup
	//
	// // Multiple goroutines read and write same map
	// wg2.Add(2)
	//
	// go func() {
	//     defer wg2.Done()
	//     for i := 0; i < 1000; i++ {
	//         data["count"] = i // Write
	//     }
	// }()
	//
	// go func() {
	//     defer wg2.Done()
	//     for i := 0; i < 1000; i++ {
	//         _ = data["count"] // Read
	//     }
	// }()
	//
	// wg2.Wait()
	fmt.Println("(Map race condition example skipped - would panic!)")

	// === EXAMPLE 3: Solution 1 - Using Mutex ===

	fmt.Println("\n--- Solution 1: Mutex ---")
	var counterMutex int
	var mu sync.Mutex // Lock to protect counter
	var wg3 sync.WaitGroup

	wg3.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg3.Done()
			mu.Lock() // Acquire lock - other goroutines wait
			counterMutex++
			mu.Unlock() // Release lock
		}()
	}

	wg3.Wait()
	fmt.Printf("Counter with Mutex: %d (always 100!)\n", counterMutex)
	// Mutex ensures only one goroutine accesses counter at a time

	// === EXAMPLE 4: Solution 2 - Using Channels ===

	fmt.Println("\n--- Solution 2: Channels ---")
	// Channel-based counter (safe by design)
	// STRATEGY: 1 manager goroutine handles ALL counter increments
	// Workers don't touch counter directly, only send messages
	counterChan := make(chan int)

	// MANAGER GOROUTINE EXECUTION TIMELINE:
	// 1. Manager starts immediately and runs
	// 2. Hits: for inc := range counterChan
	// 3. BLOCKS/PAUSES here - waiting for worker messages
	// 4. When worker sends data: manager WAKES UP
	// 5. Executes: count += inc
	// 6. Goes back to step 3 - waiting for next message
	// Key: Manager doesn't get "created" when worker sends data
	//      Manager is ALREADY RUNNING and WAITING!
	go func() {
		count := 0                     // Only this manager goroutine touches count!
		for inc := range counterChan { // ← BLOCKS here until worker sends data
			count += inc // Update count safely (no race)
		}
	}()

	var wg4 sync.WaitGroup
	wg4.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg4.Done()
			counterChan <- 1 // Send increment to manager goroutine
		}()
	}

	wg4.Wait()
	close(counterChan)
	fmt.Println("Counter via channels: (safe synchronization)")

	// === EXAMPLE 5: Race condition with struct ===

	fmt.Println("\n--- Race Condition with Struct ---")
	type Account struct {
		Balance int
	}

	_ = &Account{Balance: 1000} // Not used in example, just showing structure
	var wg5 sync.WaitGroup

	// Multiple goroutines withdrawing simultaneously
	wg5.Add(10)
	for i := 0; i < 10; i++ {
		go func() {
			defer wg5.Done()
			// ❌ UNSAFE: Race condition!
			// if account.Balance >= 100 {
			//     account.Balance -= 100  // Could go negative!
			// }
		}()
	}

	wg5.Wait()
	fmt.Println("Example 5: Race condition with struct (skipped for safety)")

	// === EXAMPLE 6: Protected struct access with Mutex ===

	fmt.Println("\n--- Protected Struct with Mutex ---")
	type SafeAccount struct {
		mu      sync.Mutex
		Balance int
	}

	safeAccount := &SafeAccount{Balance: 1000}
	var wg6 sync.WaitGroup

	wg6.Add(10)
	for i := 0; i < 10; i++ {
		go func() {
			defer wg6.Done()
			safeAccount.mu.Lock()
			defer safeAccount.mu.Unlock()
			// ✅ SAFE: Only one goroutine accesses at a time
			if safeAccount.Balance >= 100 {
				safeAccount.Balance -= 100
			}
		}()
	}

	wg6.Wait()
	fmt.Printf("Safe account balance: %d\n", safeAccount.Balance)

	// === EXAMPLE 7: Read-Write Mutex (better for read-heavy workloads) ===

	fmt.Println("\n--- RWMutex (Multiple Readers) ---")
	type Cache struct {
		mu   sync.RWMutex
		data map[string]string
	}

	cache := &Cache{data: make(map[string]string)}

	var wg7 sync.WaitGroup

	// 1 writer
	wg7.Add(1)
	go func() {
		defer wg7.Done()
		cache.mu.Lock() // Exclusive lock
		cache.data["key"] = "value"
		cache.mu.Unlock()
	}()

	// 5 readers (can read simultaneously while writer is not writing)
	wg7.Add(5)
	for i := 0; i < 5; i++ {
		go func() {
			defer wg7.Done()
			cache.mu.RLock() // Shared read lock
			_ = cache.data["key"]
			cache.mu.RUnlock()
		}()
	}

	wg7.Wait()
	fmt.Println("Cache access completed safely")

	// === EXAMPLE 8: Atomic operations (lightweight) ===

	fmt.Println("\n--- Atomic Operations ---")
	// Atomic: Lock-free synchronization for simple operations
	// Faster than Mutex for just incrementing/comparing values
	var atomicCounter int64
	var wg8 sync.WaitGroup

	wg8.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg8.Done()
			// atomic.AddInt64 increments atomically without locks
			atomic.AddInt64(&atomicCounter, 1) // ✅ Safe!
		}()
	}

	wg8.Wait()
	fmt.Printf("Atomic counter: %d\n", atomic.LoadInt64(&atomicCounter))

	// === TIPS ===
	fmt.Println("\n--- Race Condition Detection ---")
	fmt.Println("Use: go run -race main.go")
	fmt.Println("The -race flag detects race conditions at runtime!")
	fmt.Println("Example: go test -race ./...")
}
