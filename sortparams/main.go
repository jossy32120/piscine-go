package main

import (
	"os"
	"sort"
)

func main() {

	args := os.Args[1:]

	sort.Strings(args)

	for _, arg := range args {
		_, _ = os.Stdout.WriteString(arg + "\n")
	}
}
