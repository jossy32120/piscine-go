package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var isUpper bool
	var args []string

	// Check if the first argument is the --upper flag
	if len(os.Args) > 1 && os.Args[1] == "--upper" {
		isUpper = true
		args = os.Args[2:] // Skip the --upper flag
	} else {
		args = os.Args[1:] // No flag, use all arguments
	}

	// Process each argument
	for _, arg := range args {
		// Convert argument to integer
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 || n > 26 {
			// If not a valid number between 1 and 26, print a space
			fmt.Print(" ")
		} else {
			// Find the corresponding letter
			letter := string(rune('a' + n - 1)) // Convert number to letter (1 -> 'a', 2 -> 'b', etc.)

			if isUpper {
				letter = strings.ToUpper(letter) // Convert to uppercase if flag is set
			}

			// Print the letter
			fmt.Print(letter)
		}
	}

	// Print a newline after the output
	fmt.Println()
}
