package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	args := os.Args[1:]

	// If no arguments or help flag
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var insertStr string
	var shouldOrder bool
	var mainStr string

	// Parse flags
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if strings.HasPrefix(arg, "--insert=") || strings.HasPrefix(arg, "-i=") {
			// Handle --insert=value or -i=value
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) == 2 {
				insertStr = parts[1]
			}
		} else if arg == "--insert" || arg == "-i" {
			// Handle --insert value or -i value
			if i+1 < len(args) {
				insertStr = args[i+1]
				i++ // Skip next argument
			}
		} else if arg == "--order" || arg == "-o" {
			shouldOrder = true
		} else {
			// This should be the main string (not a flag)
			if mainStr == "" {
				mainStr = arg
			}
		}
	}

	// If no main string found, print help
	if mainStr == "" {
		printHelp()
		return
	}

	// Insert string if specified
	result := mainStr
	if insertStr != "" {
		result = mainStr + insertStr
	}

	// Order if specified
	if shouldOrder {
		chars := strings.Split(result, "")
		sort.Strings(chars)
		result = strings.Join(chars, "")
	}

	fmt.Println(result)
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}
