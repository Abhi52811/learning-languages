package main

import (
	"fmt"
	"time"
)

func main() {
	// ---- the one-line mental model ----
	// defer schedules a call to run when the CURRENT function returns - not when the defer
	// statement itself is reached. Everything else about defer follows from that one rule.
	fmt.Println("---- basic defer timing ----")
	basicTiming()

	// ---- defer evaluates the FUNCTION VALUE immediately too, not just the arguments ----
	// if you defer a method call, the receiver is captured now, exactly like an argument
	fmt.Println("---- defer captures the receiver immediately ----")
	c := &Counter{name: "c1"}
	defer fmt.Println("deferred print of c.name in main:", c.name) // captures "c1" now
	c.name = "renamed"
	fmt.Println("c.name is now:", c.name)

	// ---- real-world use #1: a mutex-style "always release what you acquire" pattern ----
	fmt.Println("---- lock/unlock pattern ----")
	withLock()

	// ---- real-world use #2: timing/instrumentation - measure a function's own duration ----
	// defer lets the "stop the clock" code sit right next to "start the clock", no matter
	// how many early returns the function has
	fmt.Println("---- timing a function with defer ----")
	slowOperation()

	// ---- real-world use #3: closing something that was just opened, defensively ----
	fmt.Println("---- simulated file-like resource ----")
	readFile("data.txt")

	// ---- defer + closures over loop variables: Go 1.22+ gives each iteration its own variable ----
	// in older Go (pre-1.22) all three closures below would have shared ONE "i", printing 3,3,3
	// modern Go (1.22+) creates a fresh "i" per iteration, so this correctly prints 0,1,2
	fmt.Println("---- defer inside a loop, closing over the loop variable ----")
	loopWithDeferredClosures()

	// ---- nested function calls each have their OWN defer stack ----
	// defers in an inner function always run (on that function's return) before the
	// outer function's own defers get a chance to run
	fmt.Println("---- defers are per-function, inner finishes before outer's defers ----")
	outer()
}

func basicTiming() {
	fmt.Println("1: function body starts")
	defer fmt.Println("3: this was deferred first, printed last among these two")
	defer fmt.Println("2: this was deferred second, printed first (LIFO)")
	fmt.Println("1: function body ends, now defers run in reverse order")
}

type Counter struct {
	name  string
	count int
}

func (c *Counter) Increment() {
	c.count++
}

type Mutex struct {
	locked bool
}

func (m *Mutex) Lock()   { m.locked = true; fmt.Println("locked") }
func (m *Mutex) Unlock() { m.locked = false; fmt.Println("unlocked") }

func withLock() {
	m := &Mutex{}
	m.Lock()
	defer m.Unlock() // guaranteed to run even if we return early or panic below

	fmt.Println("doing protected work")
	if true {
		fmt.Println("returning early, but Unlock still runs")
		return
	}
	fmt.Println("unreachable")
}

func slowOperation() {
	start := time.Now()
	defer func() {
		fmt.Println("slowOperation took:", time.Since(start))
	}()

	total := 0
	for i := 0; i < 1_000_000; i++ {
		total += i
	}
	fmt.Println("computed total:", total)
}

type fakeFile struct {
	name string
}

func (f *fakeFile) Close() {
	fmt.Println("closing file:", f.name)
}

func openFile(name string) *fakeFile {
	fmt.Println("opening file:", name)
	return &fakeFile{name: name}
}

func readFile(name string) {
	f := openFile(name)
	defer f.Close() // cleanup lives right next to acquisition, regardless of exit path

	fmt.Println("reading from", f.name)
}

func loopWithDeferredClosures() {
	for i := 0; i < 3; i++ {
		defer func() {
			fmt.Println("deferred closure sees i =", i)
		}()
	}
	fmt.Println("loop finished, now the 3 deferred closures run in LIFO order")
}

func inner() {
	defer fmt.Println("inner's defer runs first")
	fmt.Println("inner body running")
}

func outer() {
	defer fmt.Println("outer's defer runs second")
	inner()
	fmt.Println("outer body running, after inner fully returned")
}
