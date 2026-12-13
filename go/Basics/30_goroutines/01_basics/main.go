package main

import (
	"fmt"
	"time"
)

// worker runs in its own goroutine and reports its id when finished.
func worker(id int, done chan<- int) {
	time.Sleep(10 * time.Millisecond)
	done <- id
}

func main() {
	// 1. The go keyword starts a function in a goroutine; main does not wait for it.
	done := make(chan int)
	for i := 1; i <= 3; i++ {
		go worker(i, done)
	}

	// Finish order varies, so sum the ids to keep the output stable.
	total := 0
	for i := 0; i < 3; i++ {
		total += <-done
	}
	fmt.Println("sum of worker ids:", total)

	// 2. Pass loop values as arguments so each goroutine gets its own copy.
	names := []string{"alice", "bob", "carol"}
	got := make(chan string)
	for _, name := range names {
		go func(n string) {
			got <- n
		}(name)
	}
	seen := map[string]bool{}
	for range names {
		seen[<-got] = true
	}
	fmt.Println("received all names:", len(seen) == len(names))

	// 3. An unbuffered channel makes the receiver wait for the sender.
	result := make(chan int)
	fmt.Println("main: starting goroutine")
	go func() {
		fmt.Println("goroutine: computing")
		result <- 6 * 7
	}()
	fmt.Println("main: got", <-result)

	// When main returns, all goroutines stop, even ones still running.
	go func() {
		time.Sleep(time.Second)
		fmt.Println("never printed")
	}()
	fmt.Println("main: exiting")
}
