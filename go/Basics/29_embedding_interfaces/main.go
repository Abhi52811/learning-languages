package main

import "fmt"

// Three basic interfaces - each defines one method
type Reader interface {
	Read() string // Method to read data
}

type Writer interface {
	Write(s string) // Method to write data
}

type Closer interface {
	Close() error // Method to close resource
}

// Interface embedding: ReadWriteCloser has all 3 methods
// Any type implementing all 3 satisfies this interface
type ReadWriteCloser interface {
	Reader // Includes Read() method
	Writer // Includes Write() method
	Closer // Includes Close() method
}

// File struct implements all 3 methods above
type File struct {
	name string   // File name
	data []string // Stores written data
}

// Read method - returns all data stored in file
func (f *File) Read() string {
	return fmt.Sprint(f.data)
}

// Write method - appends data to file
func (f *File) Write(s string) {
	f.data = append(f.data, s)
}

// Close method - closes the file
func (f *File) Close() error {
	fmt.Println("closing", f.name)
	return nil
}

// LoggedWriter embeds Writer interface as a field
// By embedding Writer interface, LoggedWriter automatically has Write() method
// BUT we can OVERRIDE it with our own implementation
type LoggedWriter struct {
	Writer        // Embedded interface - holds File, Buffer, or any Writer implementation
	prefix string // Prefix to add before each write
}

// THIS IS KEY: We OVERRIDE the embedded Write() method
// When you embed interface and define same method, your version takes priority
// Caller calls: logged.Write("message")
// Go finds: LoggedWriter.Write() (not File.Write!) and calls it
func (l LoggedWriter) Write(s string) {
	// Inside, we can still access the embedded Writer's Write method explicitly
	// l.Writer points to the actual File instance
	// l.Writer.Write() calls File.Write() with the prefixed message
	l.Writer.Write(l.prefix + s)
}

func main() {
	// === EXAMPLE 1: Interface Embedding ===

	// File implements all 3 methods, so satisfies ReadWriteCloser interface
	var rwc ReadWriteCloser = &File{name: "notes.txt"}

	// Can call all 3 methods on rwc
	rwc.Write("hello")               // Uses File.Write()
	rwc.Write("world")               // Uses File.Write()
	fmt.Println("read:", rwc.Read()) // Uses File.Read()

	// === EXAMPLE 2: Smaller Interface from Larger ===

	// Larger interface can be treated as smaller one (has all needed methods)
	// ReadWriteCloser has 3 methods, Reader only needs 1 method: Read()
	var r Reader = rwc
	fmt.Println("via Reader:", r.Read()) // Uses File.Read()

	// === EXAMPLE 3: Type Assertion ===

	// Type assertion: check if value also implements Closer
	// Store rwc as empty interface (can hold any type)
	var any1 interface{} = rwc

	// Try to assert it's a Closer (has Close() method)
	if c, ok := any1.(Closer); ok {
		c.Close() // Calls File.Close()
	}

	// === EXAMPLE 4: Struct Embedding Interface ===

	// Struct embedding interface: LoggedWriter wraps any Writer
	// LoggedWriter.Writer field holds the actual implementation (File)
	f := &File{name: "log.txt"}

	// Create LoggedWriter with File as Writer and "[log] " as prefix
	logged := LoggedWriter{Writer: f, prefix: "[log] "}

	// CALL FLOW:
	// 1. logged.Write("started") is called
	// 2. Go looks for Write method on LoggedWriter
	// 3. FINDS IT! (the one we defined above with override)
	// 4. Executes: l.Writer.Write(l.prefix + s)
	// 5. l.Writer is the File instance
	// 6. Calls File.Write("[log] started")
	logged.Write("started")

	// Read from underlying file to see the prefixed message
	fmt.Println("logged read:", f.Read())
}
