package main

import (
	"fmt"
	"os"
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
	i := 0
	for i < len(args) {
		arg := args[i]

		if hasPrefix(arg, "--insert=") {
			insertStr = getValueAfterEqual(arg)
			i++
		} else if hasPrefix(arg, "-i=") {
			insertStr = getValueAfterEqual(arg)
			i++
		} else if arg == "--insert" || arg == "-i" {
			if i+1 < len(args) {
				insertStr = args[i+1]
				i += 2
			} else {
				i++
			}
		} else if arg == "--order" || arg == "-o" {
			shouldOrder = true
			i++
		} else {
			// This should be the main string (not a flag)
			mainStr = arg
			i++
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
		result = sortString(result)
	}

	fmt.Println(result)
}

// Custom string functions to replace strings package
func hasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

func getValueAfterEqual(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[i+1:]
		}
	}
	return ""
}

// Custom sort function to replace sort package
func sortString(s string) string {
	// Convert string to slice of bytes for sorting
	bytes := []byte(s)

	// Bubble sort
	for i := 0; i < len(bytes); i++ {
		for j := i + 1; j < len(bytes); j++ {
			if bytes[i] > bytes[j] {
				bytes[i], bytes[j] = bytes[j], bytes[i]
			}
		}
	}

	return string(bytes)
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}
