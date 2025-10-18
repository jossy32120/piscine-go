package main

import (
	"fmt"
	"os"
)

func printHelp() {
	// Print the help message in the required format
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\tThis flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\tThis flag will behave like a boolean, if it is called it will order the argument.")
}

func bubbleSort(s []rune) {
	// Implement Bubble Sort for sorting the string in ASCII order
	n := len(s)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if s[j] > s[j+1] {
				// Swap characters if they are in the wrong order
				s[j], s[j+1] = s[j+1], s[j]
			}
		}
	}
}

func main() {
	args := os.Args[1:]

	// If no arguments or --help / -h flag is provided, print help
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	// Variables to hold flags and string arguments
	var insertString string
	var orderFlag bool
	var inputString string

	// Parse the flags and arguments
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--insert", "-i":
			// The next argument should be the string to insert
			if i+1 < len(args) {
				insertString = args[i+1]
				i++ // Skip the next argument as it's part of the flag
			} else {
				// If there's no argument after --insert or -i
				fmt.Println("Error: Missing string for --insert flag.")
				return
			}
		case "--order", "-o":
			// If --order is present, set orderFlag to true
			orderFlag = true
		default:
			// First non-flag argument will be treated as the input string
			inputString = args[i]
		}
	}

	// Apply --insert flag
	if insertString != "" {
		inputString = insertString + inputString
	}

	// Apply --order flag (sort string in ASCII order)
	if orderFlag {
		// Convert string to a slice of runes (characters)
		runes := []rune(inputString)
		// Sort the slice of runes (ASCII order) using bubble sort
		bubbleSort(runes)
		// Convert back to string
		inputString = string(runes)
	}

	// Print the result
	fmt.Println(inputString)
}
