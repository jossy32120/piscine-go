package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: program -c <bytes> <file1> [file2 ...]")
		os.Exit(1)
	}

	// Parse the -c option
	if os.Args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "First argument must be -c")
		os.Exit(1)
	}

	bytesStr := os.Args[2]
	bytes, err := strconv.Atoi(bytesStr)
	if err != nil || bytes <= 0 {
		fmt.Fprintln(os.Stderr, "Byte count must be a positive integer")
		os.Exit(1)
	}

	files := os.Args[3:]
	exitStatus := 0

	for i, filename := range files {
		// Print separator between files (except for the first one)
		if i > 0 {
			fmt.Println()
		}

		// Print header for multiple files
		if len(files) > 1 {
			fmt.Printf("==> %s <==\n", filename)
		}

		// Read and process the file
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: %s\n", filename, err)
			exitStatus = 1
			continue
		}

		// Handle the content based on the byte count
		if bytes >= len(content) {
			// If requested bytes >= file size, print entire file
			fmt.Print(string(content))
		} else {
			// Print only the last 'bytes' characters
			start := len(content) - bytes
			fmt.Print(string(content[start:]))
		}
	}

	os.Exit(exitStatus)
}
