package main

import (
	"fmt"
	"time"
)

// worker reads jobs until the jobs channel is closed and sends back squares.
func worker(jobs <-chan int, results chan<- int) {
	for j := range jobs {
		results <- j * j
	}
}

// producer sends n messages on its own channel, then closes it.
func producer(name string, n int) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- fmt.Sprintf("%s-%d", name, i)
		}
	}()
	return out
}

// merge (fan-in) forwards values from a and b until both are closed.
func merge(a, b <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		// Setting a closed channel to nil makes select skip it.
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}

func main() {
	// 1. Buffered channel: sends succeed without a receiver while there is room.
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2
	fmt.Println("buffered len/cap:", len(buf), cap(buf))
	close(buf)
	for v := range buf { // range stops once the channel is closed and empty
		fmt.Println("buffered value:", v)
	}

	// 2. select with default: never blocks.
	ready := make(chan int, 1)
	select {
	case v := <-ready:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing ready")
	}
	ready <- 7
	select {
	case v := <-ready:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing ready")
	}

	// 3. select with a timeout: the slow channel loses the race.
	slow := make(chan string)
	go func() {
		time.Sleep(50 * time.Millisecond)
		slow <- "late result"
	}()
	select {
	case msg := <-slow:
		fmt.Println(msg)
	case <-time.After(10 * time.Millisecond):
		fmt.Println("timed out")
	}

	// 4. Worker pool: 3 workers share 5 jobs.
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	for w := 1; w <= 3; w++ {
		go worker(jobs, results)
	}
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	sum := 0
	for i := 0; i < 5; i++ {
		sum += <-results
	}
	fmt.Println("sum of squares:", sum)

	// 5. Fan-in: two producers merged into one stream.
	count := 0
	for range merge(producer("a", 3), producer("b", 3)) {
		count++
	}
	fmt.Println("merged messages:", count)
}
