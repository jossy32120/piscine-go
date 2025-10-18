package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Get the program name from os.Args[0]
	programPath := os.Args[0]

	// Extract just the filename from the full path
	programName := filepath.Base(programPath)

	// Print the program name
	fmt.Println(programName)
}
