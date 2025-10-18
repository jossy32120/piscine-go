package main

import "os"

func main() {

	args := os.Args[1:]

	for i := len(args) - 1; i >= 0; i-- {
		_, _ = os.Stdout.WriteString(args[i] + "\n")
	}
}
