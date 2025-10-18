package main

import (
	"fmt"
	"os"
	"sort"
)

func main() {
	// Get arguments (excluding program name)
	args := os.Args[1:]

	// Sort the arguments in ASCII order
	sort.Strings(args)

	// Print each argument on a new line
	for _, arg := range args {
		fmt.Println(arg)
	}
}
