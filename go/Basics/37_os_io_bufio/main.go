package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, line)
	return err
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return scanLines(f)
}

// scanLines works with any io.Reader, including os.Stdin for typed input.
func scanLines(r io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func main() {
	dir, err := os.MkdirTemp("", "io-demo")
	if err != nil {
		fmt.Println("mkdir:", err)
		return
	}
	defer os.RemoveAll(dir)

	// 1. Whole-file write and read.
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("line one\nline two\n"), 0644); err != nil {
		fmt.Println("write:", err)
		return
	}
	data, _ := os.ReadFile(path)
	fmt.Printf("ReadFile: %q\n", data)

	// 2. Append, then read line by line.
	if err := appendLine(path, "line three"); err != nil {
		fmt.Println("append:", err)
		return
	}
	lines, _ := readLines(path)
	fmt.Println("lines:", len(lines), lines)

	// 3. Missing files are detected with errors.Is.
	_, err = readLines(filepath.Join(dir, "missing.txt"))
	fmt.Println("missing is not-exist:", errors.Is(err, fs.ErrNotExist))

	// 4. bufio.Writer batches writes; Flush sends them to the destination.
	bw := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(bw, "buffered line 1")
	fmt.Fprintln(bw, "buffered line 2")
	bw.Flush()

	// 5. io.Copy moves bytes from any Reader to any Writer.
	n, err := io.Copy(os.Stdout, strings.NewReader("copied via io.Copy\n"))
	fmt.Println("bytes copied:", n, err)

	all, _ := io.ReadAll(strings.NewReader("abc"))
	fmt.Println("ReadAll:", string(all))
}
