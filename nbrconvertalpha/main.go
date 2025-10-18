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

	// Process each argument
	for _, arg := range args {
		// Manually convert the argument to an integer
		n := 0
		for i := 0; i < len(arg); i++ {
			// Convert character to integer (only if it's a digit)
			if arg[i] >= '0' && arg[i] <= '9' {
				n = n*10 + int(arg[i]-'0') // Build*
