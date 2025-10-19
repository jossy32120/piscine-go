package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	args := os.Args[1:]
	
	// If no arguments or help flag is provided
	if len(args) == 0 || containsHelp(args) {
		printHelp()
		return
	}
	
	var inputString string
	var insertValue string
	var shouldOrder bool
	
	// Parse command line arguments
	for i := 0; i < len(args); i++ {
		arg := args[i]
		
		switch {
		case strings.HasPrefix(arg, "--insert=") || strings.HasPrefix(arg, "-i="):
			// Handle --insert=value or -i=value format
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) == 2 {
				insertValue = parts[1]
			}
		case arg == "--insert" || arg == "-i":
			// Handle --insert value or -i value format
			if i+1 < len(args) {
				insertValue = args[i+1]
				i++ // Skip the next argument since we used it
			}
		case arg == "--order" || arg == "-o":
			shouldOrder = true
		case !strings.HasPrefix(arg, "-"):
			// This is the main string argument (not a flag)
			inputString = arg
		}
	}
	
	// If we have an insert value, append it to the input string
	if insertValue != "" {
		inputString += insertValue
	}
	
	// If order flag is provided, sort the string
	if shouldOrder {
		inputString = sortString(inputString)
	}
	
	// Output the result
	if inputString != "" {
		fmt.Println(inputString)
	}
}

// containsHelp checks if help flag is in arguments
func containsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

// sortString sorts a string by ASCII values
func sortString(s string) string {
	chars := strings.Split(s, "")
	sort.Strings(chars)
	return strings.Join(chars, "")
}

// printHelp displays the help message with proper formatting
func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}
