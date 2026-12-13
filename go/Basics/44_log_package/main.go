package main

import (
	"log"
	"os"
)

func main() {
	// Flags 0 removes the timestamp, so the output is the same on every run.
	logger := log.New(os.Stdout, "app: ", 0)

	logger.Println("---- Println ----")
	logger.Println("starting")

	logger.Println("---- Printf ----")
	logger.Printf("user %s logged in", "Ann")

	logger.Println("---- Panicln recovered ----")
	func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Println("recovered:", r)
			}
		}()
		logger.Panicln("something broke")
	}()

	// log.Fatal prints and then calls os.Exit(1), so it is not used in this example.
	logger.Println("done")
}
