package main

import "os"

func main() {
	args := os.Args[1:]

	// Bubble Sort to sort the arguments in ASCII order
	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-i-1; j++ {
			if args[j] > args[j+1] {
				// Swap the elements
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

	// Print each argument in the sorted order
	for _, arg := range args {
		_, _ = os.Stdout.WriteString(arg + "\n")
	}
}
