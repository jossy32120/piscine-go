package main

import (
	"fmt"
	"os"
)

// Custom PrintRune function (if not available from z01)
func printStr(s string) {
	for _, r := range s {
		fmt.Print(string(r))
	}
	fmt.Println()
}

// isEven checks if a number is even
func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	// Getting the length of command line arguments
	lengthOfArg := len(os.Args) - 1 // Excluding the program name itself

	// Define the messages
	EvenMsg := "I have an even number of arguments"
	OddMsg := "I have an odd number of arguments"

	// Check if the number of arguments is even or odd
	if isEven(lengthOfArg) {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}
