package main

import "os"

func main() {
	// Check if we have a "--upper" flag
	var isUpper bool
	var args []string
	if len(os.Args) > 1 && os.Args[1] == "--upper" {
		isUpper = true
		args = os.Args[2:] // Skip the --upper flag
	} else {
		args = os.Args[1:] // No flag, use all arguments
	}

	// Create a slice to store the converted letters
	var result []rune

	// Process each argument
	for _, arg := range args {
		// Manually convert the argument to an integer
		n := 0
		for i := 0; i < len(arg); i++ {
			// Convert character to integer (only if it's a digit)
			if arg[i] >= '0' && arg[i] <= '9' {
				n = n*10 + int(arg[i]-'0') // Build the number
			} else {
				n = -1 // Invalid number if any non-digit is encountered
				break
			}
		}

		// If the number is valid and between 1 and 26
		if n >= 1 && n <= 26 {
			// Convert the number to the corresponding letter
			letter := rune('a' + n - 1) // 1 -> 'a', 2 -> 'b', etc.

			// If the --upper flag is set, convert the letter to uppercase
			if isUpper {
				letter = rune(letter - 32) // Convert to uppercase by adjusting ASCII value
			}

			// Append the letter to the result slice
			result = append(result, letter)
		} else {
			// Append a space if the number is invalid or out of range
			result = append(result, ' ')
		}
	}

	// Print the result all at once
	_, _ = os.Stdout.WriteString(string(result) + "\n")
}
